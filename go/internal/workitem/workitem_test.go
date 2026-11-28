package workitem

import "testing"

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
