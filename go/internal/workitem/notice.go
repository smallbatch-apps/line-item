package workitem

import (
	"fmt"
	"os/exec"
	"strings"
)

// CurrentBranch returns the checked-out branch in dir, or "" when dir is not
// a git checkout or HEAD is detached.
func CurrentBranch(dir string) string {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return ""
	}
	branch := strings.TrimSpace(string(out))
	if branch == "HEAD" {
		return ""
	}
	return branch
}

// UnassignedNotice is the message shown at session start, or "" when the
// branch already resolves to a work item.
func (r *Resolver) UnassignedNotice(dir, branch string) string {
	if branch == "" || r.Resolve(dir, branch) != "" {
		return ""
	}
	return fmt.Sprintf("line-item: branch %q has no work item, so its cost won't reach a ticket. Assign one with: git config branch.%s.lineitem <KEY>", branch, branch)
}
