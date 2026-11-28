package server

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/smallbatch-apps/line-item/go/internal/oauth"
	"github.com/smallbatch-apps/line-item/go/internal/record"
)

// fakeGitHub plays the provider: the auth code is the person's login, the
// access token echoes it, and the profile endpoint returns that person.
func fakeGitHub(t *testing.T) *oauth.Provider {
	suffix := make([]byte, 4)
	rand.Read(suffix)
	run := hex.EncodeToString(suffix)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			r.ParseForm()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"access_token": r.Form.Get("code"), "token_type": "bearer"})
		case "/user":
			login := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			id := int64(len(login))*1_000_000 + int64(login[0])
			for _, c := range run {
				id = id*31 + int64(c)
			}
			if id < 0 {
				id = -id
			}
			json.NewEncoder(w).Encode(map[string]any{"id": id, "login": login, "name": strings.ToUpper(login[:1]) + login[1:]})
		}
	}))
	t.Cleanup(srv.Close)
	p := oauth.GitHub("id", "secret", "http://app.test/api/auth/github/callback")
	p.Config.Endpoint.AuthURL = srv.URL + "/authorize"
	p.Config.Endpoint.TokenURL = srv.URL + "/token"
	p.UserInfoURL = srv.URL + "/user"
	return p
}

type browser struct {
	t    *testing.T
	base string
	c    *http.Client
}

func newBrowser(t *testing.T, base string) *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{t: t, base: base, c: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// signIn walks the OAuth redirect dance as a browser would.
func (b *browser) signIn(login string) {
	b.t.Helper()
	resp := b.do("GET", "/auth/github/start?next=/orgs", nil, nil)
	loc, _ := url.Parse(resp.Header.Get("Location"))
	cb := b.do("GET", "/auth/github/callback?code="+login+"&state="+loc.Query().Get("state"), nil, nil)
	if cb.StatusCode != http.StatusFound || cb.Header.Get("Location") != "/orgs" {
		b.t.Fatalf("callback = %d to %q", cb.StatusCode, cb.Header.Get("Location"))
	}
}

func (b *browser) do(method, path string, body any, out any) *http.Response {
	b.t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = bytes.NewReader(data)
	}
	req, _ := http.NewRequest(method, b.base+path, r)
	resp, err := b.c.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp
}

func TestAccountsInviteAndDeviceLogin(t *testing.T) {
	pool := testDB(t)
	srv := httptest.NewServer(New(pool, Config{
		AppURL:    "http://app.test",
		Providers: map[string]*oauth.Provider{"github": fakeGitHub(t)},
	}).Handler())
	defer srv.Close()

	alice, bob := newBrowser(t, srv.URL), newBrowser(t, srv.URL)
	if resp := alice.do("GET", "/v1/session", nil, nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("signed-out session = %d", resp.StatusCode)
	}
	alice.signIn("alice")
	bob.signIn("bob")

	suffix := make([]byte, 3)
	rand.Read(suffix)
	var org orgSummary
	if resp := alice.do("POST", "/v1/orgs", map[string]string{"name": "Acme " + hex.EncodeToString(suffix)}, &org); resp.StatusCode != http.StatusCreated || org.Role != "admin" {
		t.Fatalf("create org = %d %+v", resp.StatusCode, org)
	}

	var invite struct{ URL string }
	if resp := bob.do("POST", "/v1/orgs/"+org.Slug+"/invites", nil, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("non-member invite = %d, want 404", resp.StatusCode)
	}
	alice.do("POST", "/v1/orgs/"+org.Slug+"/invites", nil, &invite)
	token := invite.URL[strings.LastIndex(invite.URL, "/")+1:]
	if !strings.HasPrefix(invite.URL, "http://app.test/invite/") {
		t.Fatalf("invite url = %q", invite.URL)
	}
	var joined struct {
		OrgSlug string `json:"org_slug"`
	}
	if resp := bob.do("POST", "/v1/invites/"+token+"/accept", nil, &joined); resp.StatusCode != http.StatusOK || joined.OrgSlug != org.Slug {
		t.Fatalf("accept = %d %+v", resp.StatusCode, joined)
	}
	if resp := bob.do("POST", "/v1/invites/"+token+"/accept", nil, nil); resp.StatusCode != http.StatusGone {
		t.Errorf("reused invite = %d, want 410", resp.StatusCode)
	}

	cli := newBrowser(t, srv.URL)
	var code struct {
		DeviceCode string `json:"device_code"`
		UserCode   string `json:"user_code"`
	}
	cli.do("POST", "/v1/device/code", map[string]string{"client_name": "bob-laptop"}, &code)
	var pending map[string]string
	cli.do("POST", "/v1/device/token", map[string]string{"device_code": code.DeviceCode}, &pending)
	if pending["error"] != "authorization_pending" {
		t.Fatalf("before approval = %v", pending)
	}
	if resp := bob.do("POST", "/v1/device/approve", map[string]string{"user_code": strings.ToLower(code.UserCode)}, nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("approve = %d", resp.StatusCode)
	}
	var issued struct{ Tokens []issuedToken }
	cli.do("POST", "/v1/device/token", map[string]string{"device_code": code.DeviceCode}, &issued)
	if len(issued.Tokens) != 1 || issued.Tokens[0].OrgSlug != org.Slug {
		t.Fatalf("issued = %+v", issued)
	}
	var again map[string]string
	if cli.do("POST", "/v1/device/token", map[string]string{"device_code": code.DeviceCode}, &again); again["error"] != "expired_token" {
		t.Errorf("second poll = %v, want expired_token", again)
	}

	bobToken := issued.Tokens[0].Token
	rec := record.Record{ID: "msg_bob_" + hex.EncodeToString(suffix), SessionID: "s", Agent: "claude-code", Model: "claude-opus-5-5",
		Timestamp: time.Now(), OutputCategory: record.Development, Usage: record.Usage{InputTokens: 10, OutputTokens: 10}}
	if code := post(t, srv.URL, bobToken, []record.Record{rec}); code != http.StatusOK {
		t.Fatalf("bob's ingest = %d", code)
	}
	var owner string
	pool.QueryRow(t.Context(), `SELECT o.slug FROM usage_events e JOIN orgs o ON o.id = e.org_id WHERE e.id = $1`, rec.ID).Scan(&owner)
	if owner != org.Slug {
		t.Errorf("bob's usage landed in %q, want %q", owner, org.Slug)
	}

	var orgView struct {
		Members []struct {
			ID   string
			Name string
		}
	}
	alice.do("GET", "/v1/orgs/"+org.Slug, nil, &orgView)
	if len(orgView.Members) != 2 || orgView.Members[1].Name != "Bob" {
		t.Fatalf("members = %+v", orgView.Members)
	}
	if resp := alice.do("DELETE", "/v1/orgs/"+org.Slug+"/members/"+orgView.Members[1].ID, nil, nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("remove bob = %d", resp.StatusCode)
	}
	if code := get(t, srv.URL, bobToken, "/v1/me", nil); code != http.StatusUnauthorized {
		t.Errorf("removed member's token = %d, want 401", code)
	}
}
