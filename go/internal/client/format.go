package client

import (
	"fmt"
	"strings"

	"github.com/smallbatch-apps/line-item/go/internal/api"
)

// Summary renders a work item's cost as a few plain lines, for the MCP tool
// and the terminal alike.
func Summary(c api.WorkItemCost) string {
	if c.Calls == 0 {
		return fmt.Sprintf("%s: no recorded AI usage yet.", c.WorkItemKey)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s over %d model calls", c.WorkItemKey, api.USD(c.TotalPUSD), c.Calls)
	if c.Includes > 0 {
		fmt.Fprintf(&b, ", including %d work items beneath it", c.Includes)
	}
	if c.FirstSeen != nil {
		fmt.Fprintf(&b, " (%s to %s)", c.FirstSeen.Local().Format("2 Jan"), c.LastSeen.Local().Format("2 Jan 15:04"))
	}
	b.WriteString("\nBy category: " + lines(c.ByCategory, func(n string) string { return strings.ReplaceAll(n, "_", " ") }))
	b.WriteString("\nBy model: " + lines(c.ByModel, func(n string) string { return n }))
	if c.UnpricedCalls > 0 {
		fmt.Fprintf(&b, "\nNot included: %d calls on models with no price yet.", c.UnpricedCalls)
	}
	return b.String()
}

func lines(ls []api.Line, name func(string) string) string {
	parts := make([]string, 0, len(ls))
	for _, l := range ls {
		parts = append(parts, name(l.Name)+" "+api.USD(l.CostPUSD))
	}
	return strings.Join(parts, ", ")
}
