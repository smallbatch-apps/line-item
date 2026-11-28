// Package pricing turns token counts into cost. Rates and costs are integer
// pico-USD, so every calculation is exact.
package pricing

import "github.com/smallbatch-apps/line-item/go/internal/record"

type Rates struct {
	Input, Output, CacheWrite5m, CacheWrite1h, CacheRead, WebSearch int64
}

// Tier is one row of the rate card for a model.
type Tier struct {
	Name        string
	AbovePrompt int64
	Rates       Rates
}

// Select picks the tier a request is billed at: fast mode, else the long
// prompt tier once the prompt exceeds its threshold, else standard. The
// rates have the US-only inference multiplier (1.1x) applied when geo is
// "us". ok is false when the model has no standard price.
func Select(tiers []Tier, speed, geo string, promptTokens int64) (string, Rates, bool) {
	var standard, long, fast *Tier
	for i := range tiers {
		switch tiers[i].Name {
		case "standard":
			standard = &tiers[i]
		case "long":
			long = &tiers[i]
		case "fast":
			fast = &tiers[i]
		}
	}
	chosen := standard
	switch {
	case speed == "fast" && fast != nil:
		chosen = fast
	case long != nil && promptTokens > long.AbovePrompt:
		chosen = long
	}
	if chosen == nil {
		return "", Rates{}, false
	}
	r := chosen.Rates
	if geo == "us" {
		r = Rates{
			Input: r.Input * 11 / 10, Output: r.Output * 11 / 10,
			CacheWrite5m: r.CacheWrite5m * 11 / 10, CacheWrite1h: r.CacheWrite1h * 11 / 10,
			CacheRead: r.CacheRead * 11 / 10, WebSearch: r.WebSearch,
		}
	}
	return chosen.Name, r, true
}

func PromptTokens(u record.Usage) int64 {
	return u.InputTokens + u.CacheWrite5mTokens + u.CacheWrite1hTokens + u.CacheReadTokens
}

func ShareCost(s record.Share, r Rates) int64 {
	return s.InputTokens*r.Input + s.CacheWrite5mTokens*r.CacheWrite5m +
		s.CacheWrite1hTokens*r.CacheWrite1h + s.CacheReadTokens*r.CacheRead
}

func OutputCost(u record.Usage, r Rates) int64 {
	return u.OutputTokens * r.Output
}

func WebSearchCost(u record.Usage, r Rates) int64 {
	return u.WebSearchRequests * r.WebSearch
}
