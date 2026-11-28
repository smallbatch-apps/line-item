package repo

import (
	"os/exec"
	"path/filepath"
	"strings"
)

type Namer struct {
	git   func(dir string, args ...string) string
	cache map[string]string
}

func NewNamer() *Namer {
	return &Namer{git: git, cache: map[string]string{}}
}

// Name identifies the repo a directory belongs to: the origin remote as
// host/owner/name, else the checkout's folder name.
func (n *Namer) Name(dir string) string {
	if dir == "" {
		return ""
	}
	if name, ok := n.cache[dir]; ok {
		return name
	}
	name := Normalize(n.git(dir, "remote", "get-url", "origin"))
	if name == "" {
		top := n.git(dir, "rev-parse", "--show-toplevel")
		if top == "" {
			top = dir
		}
		name = filepath.Base(top)
	}
	n.cache[dir] = name
	return name
}

// Normalize turns any remote URL form into host/path, dropping scheme,
// credentials and the .git suffix.
func Normalize(url string) string {
	u := strings.TrimSuffix(strings.TrimSpace(url), ".git")
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	} else if i := strings.Index(u, ":"); i >= 0 && !strings.Contains(u[:i], "/") {
		u = u[:i] + "/" + u[i+1:]
	}
	host, path, _ := strings.Cut(u, "/")
	if i := strings.LastIndex(host, "@"); i >= 0 {
		host = host[i+1:]
	}
	if path == "" {
		return host
	}
	return host + "/" + path
}

func git(dir string, args ...string) string {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
