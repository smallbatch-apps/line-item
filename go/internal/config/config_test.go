package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTokenPickedByOrg(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("LINE_ITEM_TOKEN", "")
	t.Setenv("LINE_ITEM_URL", "https://li.test")
	repo := t.TempDir()

	if _, err := SaveServer("https://li.test/", []OrgToken{{OrgSlug: "work", Token: "t-work"}, {OrgSlug: "home", Token: "t-home"}}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LINE_ITEM_ORG", "")
	if c := Load(repo); c.Token != "" {
		t.Errorf("two orgs and no LINE_ITEM_ORG should pick nothing, got %q", c.Token)
	}

	os.MkdirAll(filepath.Join(repo, ".claude"), 0o755)
	os.WriteFile(filepath.Join(repo, ".claude", "settings.json"), []byte(`{"env":{"LINE_ITEM_ORG":"home"}}`), 0o644)
	if c := Load(repo); c.Token != "t-home" || c.TokenSource != "line-item login" {
		t.Errorf("repo org home: %+v", c)
	}

	t.Setenv("LINE_ITEM_TOKEN", "explicit")
	if c := Load(repo); c.Token != "explicit" {
		t.Errorf("env token should win: %+v", c)
	}
}
