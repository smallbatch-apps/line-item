// Package api holds the read API's response types, shared by the server and
// the client so both sides agree on the wire format.
package api

import (
	"fmt"
	"time"
)

type Me struct {
	OrgSlug  string `json:"org_slug"`
	OrgName  string `json:"org_name"`
	UserName string `json:"user_name"`
	Role     string `json:"role"`
	// Frozen means the org is out of seats for this member, so uploads are
	// refused and wait in the client's outbox.
	Frozen bool `json:"frozen,omitempty"`
}

// WorkItemCost is a work item's cost so far. Money is integer pico-USD.
type WorkItemCost struct {
	WorkItemKey   string     `json:"work_item_key"`
	TotalPUSD     int64      `json:"total_pusd"`
	Calls         int64      `json:"calls"`
	UnpricedCalls int64      `json:"unpriced_calls"`
	FirstSeen     *time.Time `json:"first_seen,omitempty"`
	LastSeen      *time.Time `json:"last_seen,omitempty"`
	// Includes counts the work items beneath this one whose cost is included.
	Includes   int    `json:"includes"`
	ByCategory []Line `json:"by_category"`
	ByModel    []Line `json:"by_model"`
}

// TokenLine is a token count (or request count, for web search) and its cost.
type TokenLine struct {
	Tokens   int64 `json:"tokens"`
	CostPUSD int64 `json:"cost_pusd"`
}

type Line struct {
	Name     string `json:"name"`
	CostPUSD int64  `json:"cost_pusd"`
}

// USD formats pico-USD for people: cents above a dollar, more precision
// below it so small costs don't all read as $0.00.
func USD(pusd int64) string {
	d := float64(pusd) / 1e12
	if d >= 1 || d == 0 {
		return fmt.Sprintf("$%.2f", d)
	}
	return fmt.Sprintf("$%.4f", d)
}
