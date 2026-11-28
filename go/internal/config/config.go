// Package config finds the client's settings. Hooks and the MCP server get
// them as env vars from Claude Code; a terminal doesn't, so the repo's
// .claude settings files are read as a fallback. Env always wins. The token
// comes from LINE_ITEM_TOKEN if set, else from `line-item login`'s
// credentials, picked by the repo's LINE_ITEM_ORG.
package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// DefaultServer is the hosted line-item server.
const DefaultServer = "https://server-production-f86af503.up.railway.app"

type Config struct {
	URL           string
	Token         string
	Org           string
	BranchPattern string
	// TokenSource says where Token came from, for `line-item status`.
	TokenSource string
}

func Load(dir string) Config {
	env := map[string]string{}
	root := repoRoot(dir)
	for _, name := range []string{"settings.json", "settings.local.json"} {
		var s struct {
			Env map[string]string `json:"env"`
		}
		data, err := os.ReadFile(filepath.Join(root, ".claude", name))
		if err == nil && json.Unmarshal(data, &s) == nil {
			for k, v := range s.Env {
				env[k] = v
			}
		}
	}
	get := func(k string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return env[k]
	}
	cfg := Config{URL: get("LINE_ITEM_URL"), Token: get("LINE_ITEM_TOKEN"), Org: get("LINE_ITEM_ORG"), BranchPattern: get("LINE_ITEM_BRANCH_PATTERN")}
	if cfg.URL == "" {
		cfg.URL = DefaultServer
	}
	switch {
	case cfg.Token != "":
		cfg.TokenSource = "LINE_ITEM_TOKEN"
	default:
		if t, ok := LoadCredentials().tokenFor(cfg.URL, cfg.Org); ok {
			cfg.Token, cfg.Org = t.Token, t.OrgSlug
			cfg.TokenSource = "line-item login"
		}
	}
	return cfg
}

func repoRoot(dir string) string {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return dir
	}
	return strings.TrimSpace(string(out))
}
