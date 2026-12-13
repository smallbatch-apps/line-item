package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/api"
	"github.com/smallbatch-apps/line-item/go/internal/apitoken"
	"github.com/smallbatch-apps/line-item/go/internal/billing"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
	"github.com/smallbatch-apps/line-item/go/internal/oauth"
)

type fakeProvider struct{ sub billing.Subscription }

func (f *fakeProvider) Name() string { return "fake" }
func (f *fakeProvider) Mode() string { return "test" }
func (f *fakeProvider) Checkout(context.Context, billing.CheckoutRequest) (string, error) {
	return "https://pay.test/checkout", nil
}
func (f *fakeProvider) ChangePlan(_ context.Context, _, product string) error {
	f.sub.ProductID = product
	return nil
}
func (f *fakeProvider) Portal(context.Context, string, string) (string, error) {
	return "https://pay.test/portal", nil
}
func (f *fakeProvider) Webhook(_ []byte, h http.Header) (string, error) {
	if h.Get("X-Signed") != "yes" {
		return "", billing.ErrInvalidWebhook
	}
	return f.sub.ID, nil
}
func (f *fakeProvider) Subscription(context.Context, string) (billing.Subscription, error) {
	return f.sub, nil
}

func TestSeatsFreezeUploadsPastTheLimit(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	for _, plan := range []string{"small", "unlimited"} {
		pool.Exec(ctx, "INSERT INTO provider_products (provider, plan, product_id) VALUES ('fake', $1, $2) ON CONFLICT DO NOTHING", plan, "prod_"+plan)
	}
	suffix := make([]byte, 4)
	rand.Read(suffix)
	slug := "bill-" + hex.EncodeToString(suffix)
	admin, err := Seed(ctx, pool, slug, "Billing org", "Admin")
	if err != nil {
		t.Fatal(err)
	}
	var org pgtype.UUID
	pool.QueryRow(ctx, "SELECT id FROM orgs WHERE slug = $1", slug).Scan(&org)

	fake := &fakeProvider{}
	srv := httptest.NewServer(New(pool, Config{AppURL: "http://app.test", Billing: billing.New(pool, fake)}).Handler())
	defer srv.Close()
	webhook := func(signed bool) int {
		req, _ := http.NewRequest("POST", srv.URL+"/webhooks/fake", strings.NewReader("{}"))
		if signed {
			req.Header.Set("X-Signed", "yes")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	frozen := func(token string) bool {
		var me api.Me
		get(t, srv.URL, token, "/v1/me", &me)
		return me.Frozen
	}

	if code := post(t, srv.URL, admin, testRecords()); code != http.StatusOK {
		t.Fatalf("upload during trial = %d", code)
	}
	pool.Exec(ctx, "UPDATE subscriptions SET trial_ends_at = now() - interval '1 day' WHERE org_id = $1", org)
	if code := post(t, srv.URL, admin, testRecords()); code != http.StatusPaymentRequired || !frozen(admin) {
		t.Fatalf("upload after trial = %d, want 402 and frozen", code)
	}

	fake.sub = billing.Subscription{
		ID: "sub_1", CustomerID: "cus_1", ProductID: "prod_small", OrgID: uuidString(org),
		Status: billing.Active, PaidUntil: time.Now().Add(30 * 24 * time.Hour),
	}
	if code := webhook(false); code != http.StatusUnauthorized {
		t.Errorf("unsigned webhook = %d, want 401", code)
	}
	if code := webhook(true); code != http.StatusNoContent {
		t.Fatalf("webhook = %d", code)
	}
	if code := post(t, srv.URL, admin, testRecords()); code != http.StatusOK {
		t.Fatalf("upload on small plan = %d", code)
	}

	q := dbq.New(pool)
	var eleventh string
	for i := 2; i <= 11; i++ {
		user, err := q.CreateUser(ctx, fmt.Sprintf("Dev %d", i))
		if err != nil {
			t.Fatal(err)
		}
		q.AddMember(ctx, dbq.AddMemberParams{OrgID: org, UserID: user, Role: "member"})
		eleventh = apitoken.New()
		q.CreateToken(ctx, dbq.CreateTokenParams{OrgID: org, UserID: user, TokenHash: apitoken.Hash(eleventh)})
	}
	if code := post(t, srv.URL, eleventh, testRecords()); code != http.StatusPaymentRequired || !frozen(eleventh) {
		t.Errorf("11th seat upload = %d, want 402 and frozen", code)
	}
	if code := post(t, srv.URL, admin, testRecords()); code != http.StatusOK || frozen(admin) {
		t.Errorf("1st seat upload = %d, want 200 and not frozen", code)
	}

	fake.sub.ProductID = "prod_unlimited"
	webhook(true)
	if code := post(t, srv.URL, eleventh, testRecords()); code != http.StatusOK {
		t.Errorf("11th seat on unlimited = %d", code)
	}
}

func TestAdminsChangeOtherMembersRoles(t *testing.T) {
	pool := testDB(t)
	srv := httptest.NewServer(New(pool, Config{
		AppURL:    "http://app.test",
		Providers: map[string]*oauth.Provider{"github": fakeGitHub(t)},
	}).Handler())
	defer srv.Close()

	alice, bob := newBrowser(t, srv.URL), newBrowser(t, srv.URL)
	alice.signIn("alice")
	bob.signIn("bob")
	suffix := make([]byte, 3)
	rand.Read(suffix)
	var org orgSummary
	alice.do("POST", "/v1/orgs", map[string]string{"name": "Roles " + hex.EncodeToString(suffix)}, &org)
	var invite struct{ URL string }
	alice.do("POST", "/v1/orgs/"+org.Slug+"/invites", nil, &invite)
	bob.do("POST", "/v1/invites/"+invite.URL[strings.LastIndex(invite.URL, "/")+1:]+"/accept", nil, nil)

	var members struct {
		Members []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"members"`
	}
	alice.do("GET", "/v1/orgs/"+org.Slug, nil, &members)
	ids := map[string]string{}
	for _, m := range members.Members {
		ids[m.Name] = m.ID
	}
	role := func(b *browser, who, to string) int {
		return b.do("PUT", "/v1/orgs/"+org.Slug+"/members/"+ids[who]+"/role", map[string]string{"role": to}, nil).StatusCode
	}

	if code := role(bob, "Alice", "member"); code != http.StatusForbidden {
		t.Errorf("member changing a role = %d, want 403", code)
	}
	if code := role(alice, "Alice", "member"); code != http.StatusBadRequest {
		t.Errorf("admin changing own role = %d, want 400", code)
	}
	if code := role(alice, "Bob", "admin"); code != http.StatusNoContent {
		t.Fatalf("promote = %d", code)
	}
	if code := role(bob, "Alice", "member"); code != http.StatusNoContent {
		t.Errorf("new admin demoting the other = %d", code)
	}
}
