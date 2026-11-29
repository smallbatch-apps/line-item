// Package ingest prepares wire records for storage: categories for subagent
// inferences, and input shares that always sum to the record's totals.
package ingest

import (
	"sort"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

var known = map[record.Category]bool{
	record.Development: true, record.TestExecution: true, record.Lint: true,
	record.CodeReview: true, record.Planning: true, record.Exploration: true,
}

// SubagentCategory maps a subagent's labels to a category. Only known names
// are mapped; anything else is development, the catch-all.
func SubagentCategory(agent, subagentType, skill string) record.Category {
	if agent != "claude-code" {
		return record.Development
	}
	switch skill {
	case "code-review", "review", "security-review":
		return record.CodeReview
	}
	switch subagentType {
	case "Explore":
		return record.Exploration
	case "Plan":
		return record.Planning
	}
	return record.Development
}

// Normalize returns the record ready to store. Subagent inferences get one
// share in their mapped category. Unknown categories become development, and
// shares that don't sum to the totals are replaced by a single development
// share, so no token is ever dropped.
func Normalize(r record.Record) record.Record {
	if r.SubagentID != "" {
		c := SubagentCategory(r.Agent, r.SubagentType, r.Skill)
		r.OutputCategory = c
		r.InputShares = []record.Share{whole(r.Usage, c)}
		return r
	}
	r.OutputCategory = orDevelopment(r.OutputCategory)

	merged := map[record.Category]record.Share{}
	for _, s := range r.InputShares {
		c := orDevelopment(s.Category)
		m := merged[c]
		m.Category = c
		m.InputTokens += s.InputTokens
		m.CacheWrite5mTokens += s.CacheWrite5mTokens
		m.CacheWrite1hTokens += s.CacheWrite1hTokens
		m.CacheReadTokens += s.CacheReadTokens
		merged[c] = m
	}
	var shares []record.Share
	var sum record.Share
	for _, s := range merged {
		if s.InputTokens < 0 || s.CacheWrite5mTokens < 0 || s.CacheWrite1hTokens < 0 || s.CacheReadTokens < 0 {
			shares = nil
			break
		}
		sum.InputTokens += s.InputTokens
		sum.CacheWrite5mTokens += s.CacheWrite5mTokens
		sum.CacheWrite1hTokens += s.CacheWrite1hTokens
		sum.CacheReadTokens += s.CacheReadTokens
		shares = append(shares, s)
	}
	if shares == nil || sum != whole(r.Usage, "") {
		shares = []record.Share{whole(r.Usage, record.Development)}
	}
	sort.Slice(shares, func(i, j int) bool { return shares[i].Category < shares[j].Category })
	r.InputShares = shares
	return r
}

func whole(u record.Usage, c record.Category) record.Share {
	return record.Share{
		Category: c, InputTokens: u.InputTokens, CacheWrite5mTokens: u.CacheWrite5mTokens,
		CacheWrite1hTokens: u.CacheWrite1hTokens, CacheReadTokens: u.CacheReadTokens,
	}
}

func orDevelopment(c record.Category) record.Category {
	if known[c] {
		return c
	}
	return record.Development
}
