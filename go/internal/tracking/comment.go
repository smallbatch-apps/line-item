package tracking

import (
	"fmt"
	"strings"

	"github.com/smallbatch-apps/line-item/go/internal/adapters/jira"
	"github.com/smallbatch-apps/line-item/go/internal/api"
	"github.com/smallbatch-apps/line-item/go/internal/cost"
)

// timelineComment is the summary posted on every status change: the total so
// far, then where it went by category and by token type, each as a share of
// the total. The full breakdown lives in line-item, linked at the end.
func timelineComment(r cost.Report, from, to, link string) jira.ADF {
	summary := fmt.Sprintf(" so far, on moving from %s to %s · %d model calls", from, to, r.Calls)
	if r.Includes > 0 {
		summary += fmt.Sprintf(", including %d sub-items", r.Includes)
	}
	blocks := []jira.ADF{jira.Paragraph(jira.Bold("AI cost: "+api.USD(r.TotalPUSD)), jira.Text(summary))}

	if r.Calls > 0 {
		var cats [][]string
		for _, l := range r.ByCategory {
			cats = append(cats, []string{label(l.Name), api.USD(l.CostPUSD), share(l.CostPUSD, r.TotalPUSD)})
		}
		blocks = append(blocks,
			jira.Table([]string{"Category", "Cost", "Share"}, cats),
			jira.Table([]string{"Token type", "Cost", "Share"}, tokenRows(r.TokenTypes, r.TotalPUSD)),
		)
	}

	footer := []jira.ADF{jira.Link("Full breakdown in line-item →", link)}
	if r.UnpricedCalls > 0 {
		footer = append([]jira.ADF{jira.Text(fmt.Sprintf("%d calls on models with no price yet aren't included. ", r.UnpricedCalls))}, footer...)
	}
	return jira.Doc(append(blocks, jira.Paragraph(footer...))...)
}

// tokenRows lists the token types that cost something. Thinking is shown
// inside output, which is how it's billed.
func tokenRows(t cost.TokenTypes, total int64) [][]string {
	output := "Output"
	if t.Thinking.CostPUSD > 0 {
		output = fmt.Sprintf("Output (thinking %s)", api.USD(t.Thinking.CostPUSD))
	}
	lines := []struct {
		name string
		cost int64
	}{
		{"Input", t.Input.CostPUSD},
		{"Cache write (5 min)", t.CacheWrite5m.CostPUSD},
		{"Cache write (1 hour)", t.CacheWrite1h.CostPUSD},
		{"Cache read", t.CacheRead.CostPUSD},
		{output, t.Output.CostPUSD},
		{"Web searches", t.WebSearch.CostPUSD},
	}
	var rows [][]string
	for _, l := range lines {
		if l.cost > 0 {
			rows = append(rows, []string{l.name, api.USD(l.cost), share(l.cost, total)})
		}
	}
	return rows
}

func label(category string) string {
	s := strings.ReplaceAll(category, "_", " ")
	return strings.ToUpper(s[:1]) + s[1:]
}

func share(part, total int64) string {
	switch {
	case total == 0:
		return "–"
	case part > 0 && 100*part < total:
		return "<1%"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(part)/float64(total))
}
