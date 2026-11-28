package workitem

import (
	"os/exec"
	"regexp"
	"strings"
)

const DefaultPattern = `([A-Z][A-Z0-9]+-\d+)`

type Resolver struct {
	pattern   *regexp.Regexp
	gitConfig func(dir, key string) string
	cache     map[string]string
}

func NewResolver(pattern string) (*Resolver, error) {
	if pattern == "" {
		pattern = DefaultPattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &Resolver{pattern: re, gitConfig: gitConfig, cache: map[string]string{}}, nil
}

// Resolve returns the work item for a branch: an explicit branch assignment
// in git config wins, then the branch-name pattern, else "" (unassigned).
func (r *Resolver) Resolve(dir, branch string) string {
	if branch == "" {
		return ""
	}
	if key, ok := r.cache[dir+"\x00"+branch]; ok {
		return key
	}
	key := r.gitConfig(dir, "branch."+branch+".lineitem")
	if key == "" {
		if m := r.pattern.FindStringSubmatch(branch); m != nil {
			key = m[len(m)-1]
		}
	}
	r.cache[dir+"\x00"+branch] = key
	return key
}

func gitConfig(dir, key string) string {
	out, err := exec.Command("git", "-C", dir, "config", "--get", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
