package workitem

import (
	"os/exec"
	"strings"
)

// Explain resolves a branch like Resolve and also says why: "assignment",
// "pattern", or "" when unassigned.
func (r *Resolver) Explain(dir, branch string) (key, source string) {
	if branch == "" {
		return "", ""
	}
	if key := r.gitConfig(dir, "branch."+branch+".lineitem"); key != "" {
		return key, "assignment"
	}
	if m := r.pattern.FindStringSubmatch(branch); m != nil {
		return m[len(m)-1], "pattern"
	}
	return "", ""
}

func (r *Resolver) Pattern() string {
	return r.pattern.String()
}

// Assign stores an explicit work item for a branch in the repo's git config,
// which wins over the branch-name pattern.
func Assign(dir, branch, key string) error {
	return exec.Command("git", "-C", dir, "config", "branch."+branch+".lineitem", strings.TrimSpace(key)).Run()
}

func Unassign(dir, branch string) error {
	err := exec.Command("git", "-C", dir, "config", "--unset", "branch."+branch+".lineitem").Run()
	if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 5 {
		return nil
	}
	return err
}
