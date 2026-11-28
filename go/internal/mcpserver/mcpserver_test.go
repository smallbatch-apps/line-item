package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/smallbatch-apps/line-item/go/internal/api"
)

func TestTools(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/work-items/ABC-7/cost" || r.Header.Get("Authorization") != "Bearer tok" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(api.WorkItemCost{
			WorkItemKey: "ABC-7", TotalPUSD: 1_500_000_000_000, Calls: 12,
			ByCategory: []api.Line{{Name: "test_execution", CostPUSD: 1_000_000_000_000}, {Name: "development", CostPUSD: 500_000_000_000}},
			ByModel:    []api.Line{{Name: "claude-opus-5-5", CostPUSD: 1_500_000_000_000}},
		})
	}))
	defer srv.Close()
	t.Setenv("LINE_ITEM_URL", srv.URL)
	t.Setenv("LINE_ITEM_TOKEN", "tok")

	dir := t.TempDir()
	if err := exec.Command("git", "-C", dir, "init", "-q", "-b", "spike/login").Run(); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := New(dir, "test").Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	call := func(name string, args map[string]any) string {
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return res.Content[0].(*mcp.TextContent).Text
	}

	if got := call("get_cost_summary", nil); !strings.Contains(got, `"spike/login" has no work item`) {
		t.Errorf("unassigned branch: %q", got)
	}
	if got := call("set_work_item", map[string]any{"work_item_key": "ABC-7"}); !strings.Contains(got, "assigned to ABC-7") {
		t.Errorf("assign: %q", got)
	}
	got := call("get_cost_summary", nil)
	for _, want := range []string{"ABC-7: $1.50 over 12 model calls", "test execution $1.00", "claude-opus-5-5 $1.50"} {
		if !strings.Contains(got, want) {
			t.Errorf("summary missing %q:\n%s", want, got)
		}
	}
}
