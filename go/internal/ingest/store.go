package ingest

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
	"github.com/smallbatch-apps/line-item/go/internal/pricing"
	"github.com/smallbatch-apps/line-item/go/internal/record"
)

// Store prices and upserts records for one org and user. Re-sending a record
// replaces it, so ingestion is idempotent. Run it inside a transaction.
func Store(ctx context.Context, q *dbq.Queries, org, user pgtype.UUID, recs []record.Record) error {
	tiers, err := loadTiers(ctx, q, recs)
	if err != nil {
		return err
	}
	for _, raw := range recs {
		r := Normalize(raw)
		tier, rates, priced := pricing.Select(tiers[r.Model], r.Speed, r.InferenceGeo, pricing.PromptTokens(r.Usage))

		p := dbq.UpsertEventParams{
			OrgID: org, ID: r.ID, UserID: user, SessionID: r.SessionID, Agent: r.Agent,
			SubagentID: r.SubagentID, SubagentType: r.SubagentType, Skill: r.Skill,
			Repo: r.Repo, WorkItemKey: r.WorkItemKey, Model: r.Model, Speed: r.Speed,
			InferenceGeo: r.InferenceGeo, OccurredAt: pgtype.Timestamptz{Time: r.Timestamp, Valid: true},
			OutputCategory:     string(r.OutputCategory),
			InputTokens:        r.InputTokens,
			OutputTokens:       r.OutputTokens,
			CacheWrite5mTokens: r.CacheWrite5mTokens,
			CacheWrite1hTokens: r.CacheWrite1hTokens,
			CacheReadTokens:    r.CacheReadTokens,
			WebSearchRequests:  r.WebSearchRequests,
			WebFetchRequests:   r.WebFetchRequests,
			Effort:             r.Effort,
			ThinkingTokens:     r.ThinkingTokens,
		}
		if priced {
			p.PriceTier = pgtype.Text{String: tier, Valid: true}
			p.RateInput = i8(rates.Input)
			p.RateOutput = i8(rates.Output)
			p.RateCacheWrite5m = i8(rates.CacheWrite5m)
			p.RateCacheWrite1h = i8(rates.CacheWrite1h)
			p.RateCacheRead = i8(rates.CacheRead)
			p.RateWebSearch = i8(rates.WebSearch)
			p.OutputCost = i8(pricing.OutputCost(r.Usage, rates))
			p.WebSearchCost = i8(pricing.WebSearchCost(r.Usage, rates))
		}
		if err := q.UpsertEvent(ctx, p); err != nil {
			return err
		}
		if err := q.DeleteShares(ctx, dbq.DeleteSharesParams{OrgID: org, EventID: r.ID}); err != nil {
			return err
		}
		for _, s := range r.InputShares {
			sp := dbq.InsertShareParams{
				OrgID: org, EventID: r.ID, Category: string(s.Category),
				InputTokens: s.InputTokens, CacheWrite5mTokens: s.CacheWrite5mTokens,
				CacheWrite1hTokens: s.CacheWrite1hTokens, CacheReadTokens: s.CacheReadTokens,
			}
			if priced {
				sp.Cost = i8(pricing.ShareCost(s, rates))
			}
			if err := q.InsertShare(ctx, sp); err != nil {
				return err
			}
		}
	}
	return nil
}

func loadTiers(ctx context.Context, q *dbq.Queries, recs []record.Record) (map[string][]pricing.Tier, error) {
	seen := map[string]bool{}
	var models []string
	for _, r := range recs {
		if !seen[r.Model] {
			seen[r.Model] = true
			models = append(models, r.Model)
		}
	}
	rows, err := q.PricesForModels(ctx, models)
	if err != nil {
		return nil, err
	}
	tiers := map[string][]pricing.Tier{}
	for _, p := range rows {
		tiers[p.Model] = append(tiers[p.Model], pricing.Tier{
			Name: p.Tier, AbovePrompt: p.AppliesAbovePromptTokens,
			Rates: pricing.Rates{
				Input: p.Input, Output: p.Output, CacheWrite5m: p.CacheWrite5m,
				CacheWrite1h: p.CacheWrite1h, CacheRead: p.CacheRead, WebSearch: p.WebSearch,
			},
		})
	}
	return tiers, nil
}

func i8(v int64) pgtype.Int8 {
	return pgtype.Int8{Int64: v, Valid: true}
}
