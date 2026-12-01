// Package cost answers "what has this work item cost?" from stored usage.
// A work item's cost includes everything beneath it in the tracker's
// hierarchy, so an epic's cost covers its stories and their sub-tasks.
package cost

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/api"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

// TokenTypes is cost split by what kind of token it was spent on. Thinking
// is the reasoning part of Output, already included in it.
type TokenTypes struct {
	Input, CacheWrite5m, CacheWrite1h, CacheRead, Output, Thinking, WebSearch api.TokenLine
}

type Report struct {
	api.WorkItemCost
	TokenTypes TokenTypes
}

func ForWorkItem(ctx context.Context, q *dbq.Queries, org pgtype.UUID, key string) (Report, error) {
	keys, err := q.WorkItemTree(ctx, dbq.WorkItemTreeParams{Key: key, OrgID: org})
	if err != nil {
		return Report{}, err
	}
	totals, err := q.WorkItemTotals(ctx, dbq.WorkItemTotalsParams{OrgID: org, Keys: keys})
	if err != nil {
		return Report{}, err
	}
	cats, err := q.WorkItemCostByCategory(ctx, dbq.WorkItemCostByCategoryParams{OrgID: org, Keys: keys})
	if err != nil {
		return Report{}, err
	}
	models, err := q.WorkItemCostByModel(ctx, dbq.WorkItemCostByModelParams{OrgID: org, Keys: keys})
	if err != nil {
		return Report{}, err
	}
	tt, err := q.WorkItemCostByTokenType(ctx, dbq.WorkItemCostByTokenTypeParams{OrgID: org, Keys: keys})
	if err != nil {
		return Report{}, err
	}

	r := Report{WorkItemCost: api.WorkItemCost{
		WorkItemKey: key, Calls: totals.Calls, UnpricedCalls: totals.UnpricedCalls,
		Includes: len(keys) - 1, ByCategory: []api.Line{}, ByModel: []api.Line{},
	}}
	if totals.FirstSeen.Valid {
		r.FirstSeen, r.LastSeen = &totals.FirstSeen.Time, &totals.LastSeen.Time
	}
	for _, row := range cats {
		r.ByCategory = append(r.ByCategory, api.Line{Name: row.Category, CostPUSD: row.Cost})
		r.TotalPUSD += row.Cost
	}
	for _, row := range models {
		r.ByModel = append(r.ByModel, api.Line{Name: row.Model, CostPUSD: row.Cost})
	}
	r.TokenTypes = TokenTypes{
		Input:        api.TokenLine{Tokens: tt.InputTokens, CostPUSD: tt.InputCost},
		CacheWrite5m: api.TokenLine{Tokens: tt.CacheWrite5mTokens, CostPUSD: tt.CacheWrite5mCost},
		CacheWrite1h: api.TokenLine{Tokens: tt.CacheWrite1hTokens, CostPUSD: tt.CacheWrite1hCost},
		CacheRead:    api.TokenLine{Tokens: tt.CacheReadTokens, CostPUSD: tt.CacheReadCost},
		Output:       api.TokenLine{Tokens: tt.OutputTokens, CostPUSD: tt.OutputCost},
		Thinking:     api.TokenLine{Tokens: tt.ThinkingTokens, CostPUSD: tt.ThinkingCost},
		WebSearch:    api.TokenLine{Tokens: tt.WebSearchRequests, CostPUSD: tt.WebSearchCost},
	}
	return r, nil
}
