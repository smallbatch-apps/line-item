package tracking

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/adapters/jira"
	"github.com/smallbatch-apps/line-item/go/internal/db"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
	"github.com/smallbatch-apps/line-item/go/internal/secretbox"
)

// fakeJira is just enough of Atlassian's OAuth and Jira's REST API.
type fakeJira struct {
	mu       sync.Mutex
	fields   map[string]float64
	comments map[string][]string
	created  int
	webhook  map[string]any
	refresh  int
}

func (f *fakeJira) handler(t *testing.T) http.Handler {
	issues := map[string]map[string]any{
		"KAN-4": {"summary": "Ability to authenticate apps", "status": map[string]any{"name": "To Do"}},
		"KAN-5": {"summary": "Create the app", "status": map[string]any{"name": "In Progress"}, "parent": map[string]any{"key": "KAN-4"}},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		body, _ := io.ReadAll(r.Body)
		p := strings.TrimPrefix(r.URL.Path, "/ex/jira/cloud-1")
		switch {
		case r.URL.Path == "/oauth/token":
			w.Header().Set("Content-Type", "application/json")
			f.refresh++
			json.NewEncoder(w).Encode(map[string]any{
				"access_token": "access-" + string(rune('0'+f.refresh)), "refresh_token": "refresh-" + string(rune('0'+f.refresh)),
				"token_type": "Bearer", "expires_in": 1,
			})
		case r.URL.Path == "/oauth/token/accessible-resources":
			json.NewEncoder(w).Encode([]map[string]string{{"id": "cloud-1", "url": "https://acme.atlassian.net", "name": "acme"}})
		case p == "/rest/api/3/field" && r.Method == "GET":
			json.NewEncoder(w).Encode([]map[string]any{{"id": "summary", "name": "Summary", "custom": false}})
		case p == "/rest/api/3/field" && r.Method == "POST":
			f.created++
			json.NewEncoder(w).Encode(map[string]string{"id": "customfield_10100"})
		case p == "/rest/api/3/project/search":
			json.NewEncoder(w).Encode(map[string]any{"values": []map[string]string{{"key": "KAN"}}, "isLast": true})
		case p == "/rest/api/3/webhook" && r.Method == "POST":
			json.Unmarshal(body, &f.webhook)
			json.NewEncoder(w).Encode(map[string]any{"webhookRegistrationResult": []map[string]any{{"createdWebhookId": 7}}})
		case strings.HasPrefix(p, "/rest/api/3/issue/") && strings.HasSuffix(p, "/comment"):
			key := strings.Split(p, "/")[5]
			f.comments[key] = append(f.comments[key], string(body))
			w.WriteHeader(http.StatusCreated)
		case strings.HasPrefix(p, "/rest/api/3/issue/") && r.Method == "PUT":
			key := strings.Split(p, "/")[5]
			var req struct{ Fields map[string]float64 }
			json.Unmarshal(body, &req)
			f.fields[key] = req.Fields["customfield_10100"]
			w.WriteHeader(http.StatusNoContent)
		case strings.HasPrefix(p, "/rest/api/3/issue/"):
			key := strings.Split(p, "/")[5]
			json.NewEncoder(w).Encode(map[string]any{"key": key, "fields": issues[key]})
		default:
			t.Errorf("unexpected Jira call %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	})
}

func TestConnectAndStatusChange(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; run `make db` first")
	}
	ctx := context.Background()
	if err := db.Migrate(ctx, url); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	fake := &fakeJira{fields: map[string]float64{}, comments: map[string][]string{}}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()
	app := jira.NewApp("client", "app-secret", "http://app.test/api/integrations/jira/callback")
	app.Config.Endpoint.TokenURL = srv.URL + "/oauth/token"
	app.APIBase = srv.URL
	key := make([]byte, 32)
	rand.Read(key)
	box, _ := secretbox.New(base64.StdEncoding.EncodeToString(key))
	svc := New(pool, app, box, "http://app.test")

	suffix := make([]byte, 4)
	rand.Read(suffix)
	var org, user pgtype.UUID
	pool.QueryRow(ctx, "INSERT INTO orgs (slug, name) VALUES ($1, 'Acme') RETURNING id", "jira-"+hex.EncodeToString(suffix)).Scan(&org)
	pool.QueryRow(ctx, "INSERT INTO users (name) VALUES ('Admin') RETURNING id").Scan(&user)
	pool.Exec(ctx, "INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'admin')", org, user)

	if err := svc.Connect(ctx, org, user, "code"); err != nil {
		t.Fatal(err)
	}
	conn, err := dbq.New(pool).ConnectionForOrg(ctx, org)
	if err != nil {
		t.Fatal(err)
	}
	if fake.created != 1 || conn.CostFieldID != "customfield_10100" || len(conn.WebhookIds) != 1 {
		t.Fatalf("setup: field created %d times, conn %+v", fake.created, conn)
	}
	hook := fake.webhook["webhooks"].([]any)[0].(map[string]any)
	if hook["jqlFilter"] != `project IN ("KAN")` || !strings.HasSuffix(fake.webhook["url"].(string), "/api/webhooks/jira/"+uuidString(conn.ID)) {
		t.Errorf("webhook registration = %v", fake.webhook)
	}
	if strings.Contains(string(conn.RefreshToken), "refresh-") {
		t.Error("refresh token stored in the clear")
	}

	// $0.10 of usage on KAN-5 and $0.02 directly on the epic KAN-4.
	for i, k := range []string{"KAN-5", "KAN-4"} {
		pusd := []int64{100_000_000_000, 20_000_000_000}[i]
		_, err := pool.Exec(ctx, `INSERT INTO usage_events (org_id, id, user_id, session_id, agent, model, occurred_at, output_category,
			work_item_key, input_tokens, output_tokens, cache_write_5m_tokens, cache_write_1h_tokens, cache_read_tokens,
			web_search_requests, web_fetch_requests, rate_input, rate_output, output_cost, web_search_cost)
			VALUES ($1, $2, $3, 's', 'claude-code', 'claude-opus-5-5', now(), 'test_execution', $4, 0, $5::bigint / 20000000, 0, 0, 0, 0, 0, 4000000, 20000000, $5, 0)`,
			org, "evt-"+k+hex.EncodeToString(suffix), user, k, pusd)
		if err != nil {
			t.Fatal(err)
		}
	}

	payload := []byte(`{"webhookEvent":"jira:issue_updated","issue":{"key":"KAN-5","fields":{"summary":"Create the app","status":{"name":"In Review"},"parent":{"key":"KAN-4"}}},"changelog":{"items":[{"field":"status","fromString":"In Progress","toString":"In Review"}]}}`)
	signed, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"exp": time.Now().Add(time.Minute).Unix()}).SignedString([]byte("app-secret"))
	for range 2 {
		if err := svc.HandleWebhook(ctx, conn.ID, "delivery-1", "Bearer "+signed, payload); err != nil {
			t.Fatal(err)
		}
	}
	forged, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{}).SignedString([]byte("not-the-secret"))
	if err := svc.HandleWebhook(ctx, conn.ID, "delivery-2", "Bearer "+forged, payload); err == nil {
		t.Error("forged webhook accepted")
	}

	if n := len(fake.comments["KAN-5"]); n != 1 {
		t.Fatalf("KAN-5 comments = %d, want 1 (retry must not repost)", n)
	}
	comment := fake.comments["KAN-5"][0]
	for _, want := range []string{"AI cost: $0.10", "In Progress to In Review", "Test execution", "Token type", "Share", "Output", "100%",
		"Full breakdown in line-item", `"href":"http://app.test/orgs/jira-`} {
		if !strings.Contains(comment, want) {
			t.Errorf("comment missing %q", want)
		}
	}
	if strings.Contains(comment, "claude-opus-5-5") {
		t.Error("comment should no longer break cost down by model")
	}
	if fake.fields["KAN-5"] != 0.10 || fake.fields["KAN-4"] != 0.12 {
		t.Errorf("fields = %v, want KAN-5 0.10 and the epic KAN-4 0.12 (its own 0.02 plus KAN-5)", fake.fields)
	}
	wi, _ := dbq.New(pool).WorkItemByKey(ctx, dbq.WorkItemByKeyParams{OrgID: org, Key: "KAN-4"})
	if wi.Title != "Ability to authenticate apps" {
		t.Errorf("parent not fetched: %+v", wi)
	}
	latest, _ := dbq.New(pool).ConnectionByID(ctx, conn.ID)
	if tok, _ := box.Open(latest.RefreshToken); tok == "refresh-1" {
		t.Error("rotated refresh token was not saved")
	}
}
