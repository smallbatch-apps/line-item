package pricing

import (
	"testing"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

var haiku = []Tier{
	{Name: "standard", Rates: Rates{Input: 100000, CacheWrite5m: 125000, CacheRead: 10000, Output: 500000}},
	{Name: "long", AbovePrompt: 100000, Rates: Rates{Input: 500000, CacheWrite5m: 625000, CacheRead: 50000, Output: 2500000}},
}

var opus = []Tier{
	{Name: "standard", Rates: Rates{Input: 4000000, Output: 20000000, CacheRead: 200000, WebSearch: 10000000000}},
	{Name: "fast", Rates: Rates{Input: 8000000, Output: 40000000, CacheRead: 400000, WebSearch: 10000000000}},
}

func TestSelectTier(t *testing.T) {
	cases := []struct {
		tiers  []Tier
		speed  string
		prompt int64
		want   string
	}{
		{haiku, "standard", 100000, "standard"},
		{haiku, "standard", 100001, "long"},
		{opus, "fast", 500000, "fast"},
		{opus, "standard", 500000, "standard"},
	}
	for _, c := range cases {
		if got, _, _ := Select(c.tiers, c.speed, "global", c.prompt); got != c.want {
			t.Errorf("speed %s prompt %d: tier %q, want %q", c.speed, c.prompt, got, c.want)
		}
	}
	if _, _, ok := Select(nil, "standard", "", 10); ok {
		t.Error("unknown model should not price")
	}
}

func TestUSMultiplierStaysExact(t *testing.T) {
	_, r, _ := Select(haiku, "standard", "us", 10)
	if r.CacheWrite5m != 137500 || r.Input != 110000 {
		t.Errorf("us rates = %+v", r)
	}
}

// One Opus 5.5 call by hand: 2,000 fresh input, 50,000 cache read, 1,000
// output, one web search. $4/MTok * 2,000 = $0.008, $0.20/MTok * 50,000 =
// $0.01, $20/MTok * 1,000 = $0.02, search $0.01.
func TestCostsByHand(t *testing.T) {
	_, r, _ := Select(opus, "standard", "global", 52000)
	u := record.Usage{InputTokens: 2000, CacheReadTokens: 50000, OutputTokens: 1000, WebSearchRequests: 1}
	share := record.Share{InputTokens: 2000, CacheReadTokens: 50000}
	const usd = 1_000_000_000_000
	if got := ShareCost(share, r); got != usd*18/1000 {
		t.Errorf("share cost = %d pUSD, want $0.018", got)
	}
	if got := OutputCost(u, r); got != usd*2/100 {
		t.Errorf("output cost = %d", got)
	}
	if got := WebSearchCost(u, r); got != usd/100 {
		t.Errorf("web search cost = %d", got)
	}
}
