package tracking

import (
	"fmt"
	"strings"

	"github.com/smallbatch-apps/line-item/go/internal/adapters/jira"
	"github.com/smallbatch-apps/line-item/go/internal/api"
	"github.com/smallbatch-apps/line-item/go/internal/cost"
)

// timelineComment is the snapshot posted on every status change: the total
// so far, then where it went by category, model and token type.
func timelineComment(r cost.Report, from, to string) jira.ADF {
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
		var models [][]string
		for _, l := range r.ByModel {
			models = append(models, []string{l.Name, api.USD(l.CostPUSD)})
		}
		t := r.TokenTypes
		tokens := [][]string{
			{"Input", count(t.Input.Tokens), api.USD(t.Input.CostPUSD)},
			{"Cache write (5 min)", count(t.CacheWrite5m.Tokens), api.USD(t.CacheWrite5m.CostPUSD)},
			{"Cache write (1 hour)", count(t.CacheWrite1h.Tokens), api.USD(t.CacheWrite1h.CostPUSD)},
			{"Cache read", count(t.CacheRead.Tokens), api.USD(t.CacheRead.CostPUSD)},
			{"Output", count(t.Output.Tokens), api.USD(t.Output.CostPUSD)},
		}
		if t.WebSearch.Tokens > 0 {
			tokens = append(tokens, []string{"Web searches", count(t.WebSearch.Tokens), api.USD(t.WebSearch.CostPUSD)})
		}
		blocks = append(blocks,
			jira.Table([]string{"Category", "Cost", "Share"}, cats),
			jira.Table([]string{"Model", "Cost"}, models),
			jira.Table([]string{"Token type", "Tokens", "Cost"}, tokens),
		)
	}
	footer := "Recorded by line-item."
	if r.UnpricedCalls > 0 {
		footer = fmt.Sprintf("%d calls on models with no price yet aren't included. ", r.UnpricedCalls) + footer
	}
	return jira.Doc(append(blocks, jira.Paragraph(jira.Text(footer)))...)
}

func label(category string) string {
	s := strings.ReplaceAll(category, "_", " ")
	return strings.ToUpper(s[:1]) + s[1:]
}

func share(part, total int64) string {
	if total == 0 {
		return "–"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(part)/float64(total))
}

func count(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
