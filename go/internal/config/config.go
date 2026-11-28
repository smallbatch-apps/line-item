// Package config finds the client's settings. Hooks and the MCP server get
// them as env vars from Claude Code; a terminal doesn't, so the repo's
// .claude settings files are read as a fallback. Env always wins.
package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Config struct {
	URL           string
	Token         string
	BranchPattern string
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
	return Config{URL: get("LINE_ITEM_URL"), Token: get("LINE_ITEM_TOKEN"), BranchPattern: get("LINE_ITEM_BRANCH_PATTERN")}
}

func repoRoot(dir string) string {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return dir
	}
	return strings.TrimSpace(string(out))
}
