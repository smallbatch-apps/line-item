package workitem

import (
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	r, err := NewResolver("")
	if err != nil {
		t.Fatal(err)
	}
	assigned := map[string]string{"branch.login-fix.lineitem": "IPLM-1223"}
	r.gitConfig = func(_, key string) string { return assigned[key] }

	cases := map[string]string{
		"task/IPLM-1223-fix-user-login": "IPLM-1223",
		"ENG-42":                        "ENG-42",
		"login-fix":                     "IPLM-1223",
		"main":                          "",
		"":                              "",
	}
	for branch, want := range cases {
		if got := r.Resolve("/repo", branch); got != want {
			t.Errorf("Resolve(%q) = %q, want %q", branch, got, want)
		}
	}
}

func TestCustomPattern(t *testing.T) {
	r, err := NewResolver(`feature/(\d+)`)
	if err != nil {
		t.Fatal(err)
	}
	r.gitConfig = func(_, _ string) string { return "" }
	if got := r.Resolve("/repo", "feature/1223-thing"); got != "1223" {
		t.Errorf("got %q", got)
	}
}

func TestUnassignedNotice(t *testing.T) {
	r, _ := NewResolver("")
	r.gitConfig = func(_, _ string) string { return "" }
	if got := r.UnassignedNotice("/repo", "feature/ABC-12-login"); got != "" {
		t.Errorf("assigned branch got notice %q", got)
	}
	if got := r.UnassignedNotice("/repo", ""); got != "" {
		t.Errorf("no branch got notice %q", got)
	}
	got := r.UnassignedNotice("/repo", "spike/foo")
	if !strings.Contains(got, `"spike/foo"`) || !strings.Contains(got, "branch.spike/foo.lineitem") {
		t.Errorf("unassigned notice = %q", got)
	}
}
