// Package billing owns plans, subscriptions and seats. Payment providers sit
// behind Provider, so swapping one touches only its adapter. With no
// provider configured (self-hosting) every org has unlimited seats.
package billing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

const TrialLength = 14 * 24 * time.Hour

// Unlimited is the seat limit of a plan with no cap.
const Unlimited = -1

type Status string

const (
	None     Status = "none"
	Active   Status = "active"
	PastDue  Status = "past_due"
	Canceled Status = "canceled"
	Ended    Status = "ended"
)

// Subscription is a provider's subscription, normalised.
type Subscription struct {
	ID, CustomerID, ProductID string
	// OrgID is the org id the checkout was started for, echoed back by the provider.
	OrgID     string
	Status    Status
	PaidUntil time.Time
}

type CheckoutRequest struct {
	ProductID, CustomerID, Email, Name, OrgID, ReturnURL string
}

type Provider interface {
	Name() string
	// Mode is "test" or "live": which of the provider's product sets is in use.
	Mode() string
	Checkout(ctx context.Context, req CheckoutRequest) (url string, err error)
	ChangePlan(ctx context.Context, subscriptionID, productID string) error
	Portal(ctx context.Context, customerID, returnURL string) (url string, err error)
	// Webhook verifies a delivery and returns the subscription it concerns,
	// or "" when it isn't about one.
	Webhook(body []byte, header http.Header) (subscriptionID string, err error)
	Subscription(ctx context.Context, id string) (Subscription, error)
}

var ErrInvalidWebhook = errors.New("invalid webhook")

type Service struct {
	db       *pgxpool.Pool
	provider Provider
}

// New returns the billing service. provider may be nil.
func New(db *pgxpool.Pool, provider Provider) *Service {
	return &Service{db: db, provider: provider}
}

func (s *Service) Enabled() bool { return s.provider != nil }

func (s *Service) ProviderName() string {
	if s.provider == nil {
		return ""
	}
	return s.provider.Name()
}

func StartTrial(ctx context.Context, q *dbq.Queries, org pgtype.UUID) error {
	return q.CreateSubscription(ctx, dbq.CreateSubscriptionParams{
		OrgID: org, TrialEndsAt: pgtype.Timestamptz{Time: time.Now().Add(TrialLength), Valid: true},
	})
}

type State struct {
	Enabled     bool      `json:"enabled"`
	Trial       bool      `json:"trial"`
	TrialEndsAt time.Time `json:"trial_ends_at"`
	Plan        string    `json:"plan"`
	Status      Status    `json:"status"`
	PaidUntil   time.Time `json:"paid_until"`
	SeatLimit   int       `json:"seat_limit"`
	SeatsUsed   int       `json:"seats_used"`
	CanPortal   bool      `json:"can_portal"`
}

func (st State) OutOfSeats() bool {
	return st.SeatLimit != Unlimited && st.SeatsUsed > st.SeatLimit
}

// Frozen reports whether the member holding the given seat (1-based, by join
// order) is past the limit.
func (st State) Frozen(seat int) bool {
	return st.SeatLimit != Unlimited && seat > st.SeatLimit
}

func (s *Service) State(ctx context.Context, org pgtype.UUID) (State, error) {
	row, err := dbq.New(s.db).OrgBilling(ctx, org)
	if err != nil {
		return State{}, err
	}
	now := time.Now()
	st := State{
		Enabled: s.Enabled(), TrialEndsAt: row.TrialEndsAt.Time, Plan: row.Plan.String,
		Status: Status(row.Status), PaidUntil: row.PaidUntil.Time, SeatsUsed: int(row.SeatsUsed),
		CanPortal: s.Enabled() && row.CustomerID != "" && row.Provider == s.provider.Name(),
	}
	paid := st.Status == Active || st.Status == PastDue || (st.Status == Canceled && st.PaidUntil.After(now))
	switch {
	case !st.Enabled:
		st.SeatLimit = Unlimited
	case paid && row.Plan.Valid:
		st.SeatLimit = Unlimited
		if row.SeatLimit.Valid {
			st.SeatLimit = int(row.SeatLimit.Int32)
		}
	case now.Before(st.TrialEndsAt):
		st.Trial, st.SeatLimit = true, Unlimited
	default:
		st.SeatLimit = 0
	}
	return st, nil
}

// MemberFrozen reports whether a member's seat is past the org's limit.
func (s *Service) MemberFrozen(ctx context.Context, org, user pgtype.UUID) (bool, error) {
	st, err := s.State(ctx, org)
	if err != nil || st.SeatLimit == Unlimited {
		return false, err
	}
	seat, err := dbq.New(s.db).MemberSeat(ctx, dbq.MemberSeatParams{OrgID: org, UserID: user})
	return st.Frozen(int(seat)), err
}

// ChoosePlan moves a paying org to another plan, or returns a checkout URL
// for an org that isn't paying yet.
func (s *Service) ChoosePlan(ctx context.Context, org pgtype.UUID, plan, email, name, returnURL string) (string, error) {
	q := dbq.New(s.db)
	product, err := q.ProductForPlan(ctx, dbq.ProductForPlanParams{Provider: s.provider.Name(), Mode: s.provider.Mode(), Plan: plan})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("no %s %s product for plan %q", s.provider.Name(), s.provider.Mode(), plan)
	}
	if err != nil {
		return "", err
	}
	row, err := q.OrgBilling(ctx, org)
	if err != nil {
		return "", err
	}
	st, err := s.State(ctx, org)
	if err != nil {
		return "", err
	}
	paying := !st.Trial && st.SeatLimit != 0
	if paying && row.SubscriptionID != "" && row.Provider == s.provider.Name() {
		if err := s.provider.ChangePlan(ctx, row.SubscriptionID, product); err != nil {
			return "", err
		}
		return returnURL, s.Sync(ctx, row.SubscriptionID)
	}
	customer := ""
	if row.Provider == s.provider.Name() {
		customer = row.CustomerID
	}
	return s.provider.Checkout(ctx, CheckoutRequest{
		ProductID: product, CustomerID: customer, Email: email, Name: name,
		OrgID: uuidString(org), ReturnURL: returnURL,
	})
}

func (s *Service) Portal(ctx context.Context, org pgtype.UUID, returnURL string) (string, error) {
	row, err := dbq.New(s.db).OrgBilling(ctx, org)
	if err != nil {
		return "", err
	}
	return s.provider.Portal(ctx, row.CustomerID, returnURL)
}

// HandleWebhook verifies a delivery and refreshes the subscription it names
// from the provider, so retried or out-of-order deliveries are harmless.
func (s *Service) HandleWebhook(ctx context.Context, body []byte, header http.Header) error {
	id, err := s.provider.Webhook(body, header)
	if err != nil {
		return err
	}
	if id == "" {
		return nil
	}
	return s.Sync(ctx, id)
}

// Sync stores the provider's current view of a subscription on its org.
func (s *Service) Sync(ctx context.Context, subscriptionID string) error {
	sub, err := s.provider.Subscription(ctx, subscriptionID)
	if err != nil {
		return err
	}
	var org pgtype.UUID
	if err := org.Scan(sub.OrgID); err != nil {
		slog.Warn("billing: subscription has no org", "subscription", sub.ID)
		return nil
	}
	q := dbq.New(s.db)
	plan, err := q.PlanForProduct(ctx, dbq.PlanForProductParams{Provider: s.provider.Name(), Mode: s.provider.Mode(), ProductID: sub.ProductID})
	if errors.Is(err, pgx.ErrNoRows) {
		slog.Warn("billing: subscription is for an unknown product", "subscription", sub.ID, "product", sub.ProductID)
		return nil
	}
	if err != nil {
		return err
	}
	return q.SetSubscription(ctx, dbq.SetSubscriptionParams{
		OrgID: org, Plan: pgtype.Text{String: plan, Valid: true}, Status: string(sub.Status),
		PaidUntil: pgtype.Timestamptz{Time: sub.PaidUntil, Valid: !sub.PaidUntil.IsZero()},
		Provider:  s.provider.Name(), CustomerID: sub.CustomerID, SubscriptionID: sub.ID,
	})
}

func uuidString(u pgtype.UUID) string {
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
