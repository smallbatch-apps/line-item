package repo

import "testing"

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"git@github.com:smallbatch-apps/line-item.git":             "github.com/smallbatch-apps/line-item",
		"https://github.com/smallbatch-apps/line-item.git":         "github.com/smallbatch-apps/line-item",
		"https://user:secret@github.com/smallbatch-apps/line-item": "github.com/smallbatch-apps/line-item",
		"ssh://git@gitlab.example.com:2222/team/app.git":           "gitlab.example.com:2222/team/app",
		"": "",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNameFallsBackToFolder(t *testing.T) {
	n := &Namer{cache: map[string]string{}, git: func(dir string, args ...string) string {
		if args[0] == "rev-parse" {
			return "/home/dev/scratch-poc"
		}
		return ""
	}}
	if got := n.Name("/home/dev/scratch-poc/sub"); got != "scratch-poc" {
		t.Errorf("got %q", got)
	}
}
