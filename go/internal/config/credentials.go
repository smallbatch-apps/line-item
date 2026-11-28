package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Credentials are the per-org CLI tokens `line-item login` received, kept per
// server so a self-hosted server and the hosted one don't mix.
type Credentials struct {
	Servers map[string]ServerCredentials `json:"servers"`
}

type ServerCredentials struct {
	Tokens []OrgToken `json:"tokens"`
}

type OrgToken struct {
	OrgSlug string `json:"org_slug"`
	OrgName string `json:"org_name"`
	Token   string `json:"token"`
}

func credentialsPath() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "line-item", "credentials.json"), nil
}

func LoadCredentials() Credentials {
	c := Credentials{Servers: map[string]ServerCredentials{}}
	path, err := credentialsPath()
	if err != nil {
		return c
	}
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(data, &c)
	}
	if c.Servers == nil {
		c.Servers = map[string]ServerCredentials{}
	}
	return c
}

// SaveServer replaces the tokens held for one server.
func SaveServer(server string, tokens []OrgToken) (string, error) {
	c := LoadCredentials()
	c.Servers[normalize(server)] = ServerCredentials{Tokens: tokens}
	path, err := credentialsPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return "", err
	}
	return path, os.Rename(tmp, path)
}

// tokenFor picks the token for org, or the only one when org is unset.
func (c Credentials) tokenFor(server, org string) (OrgToken, bool) {
	tokens := c.Servers[normalize(server)].Tokens
	for _, t := range tokens {
		if t.OrgSlug == org {
			return t, true
		}
	}
	if org == "" && len(tokens) == 1 {
		return tokens[0], true
	}
	return OrgToken{}, false
}

func normalize(server string) string {
	return strings.TrimSuffix(server, "/")
}
