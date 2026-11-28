package claudecode

import (
	"sort"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

// ledger tracks what the main session's context is made of, by category, so
// every cache read can be split by its contents: a test log keeps costing
// test execution for as long as it stays in context.
type ledger struct {
	// Context is the category mix of the last inference's prompt, which is
	// what the next inference reads back from cache.
	Context            map[record.Category]int64 `json:"context,omitempty"`
	PrevOutput         int64                     `json:"prev_output,omitempty"`
	PrevOutputCategory record.Category           `json:"prev_output_category,omitempty"`
}

// attribute splits one inference's input-side tokens and advances the ledger.
//
// Cache reads take the context mix. A read beyond the known context is first
// the previous output (sometimes already cached), then development: the
// system prompt and tools, cached before the first call.
// Fresh tokens (input plus cache writes) first cover any shortfall between the
// known context and the read, which is context rewritten after a cache expiry
// or a compaction and keeps the old mix. The rest is the previous output,
// then whatever this inference is reading in.
func (l *ledger) attribute(u record.Usage, input, output record.Category) []record.Share {
	known := sum(l.Context)
	read := u.CacheReadTokens
	fresh := u.InputTokens + u.CacheWrite5mTokens + u.CacheWrite1hTokens

	prevCat := orDevelopment(l.PrevOutputCategory)
	excess := max(0, read-known)
	prevInRead := min(excess, l.PrevOutput)
	readWeights := copyMix(l.Context)
	readWeights[prevCat] += prevInRead
	readWeights[record.Development] += excess - prevInRead
	readMix := apportion(read, readWeights)

	rewritten := min(fresh, max(0, known-read))
	freshMix := apportion(rewritten, l.Context)
	rest := fresh - rewritten
	fromPrev := min(rest, l.PrevOutput-prevInRead)
	freshMix[prevCat] += fromPrev
	freshMix[input] += rest - fromPrev

	next := map[record.Category]int64{}
	for _, mix := range []map[record.Category]int64{readMix, freshMix} {
		for c, n := range mix {
			if n > 0 {
				next[c] += n
			}
		}
	}
	l.Context = next
	l.PrevOutput = u.OutputTokens
	l.PrevOutputCategory = output

	in := apportion(u.InputTokens, freshMix)
	w5 := apportion(u.CacheWrite5mTokens, freshMix)
	w1 := apportion(u.CacheWrite1hTokens, freshMix)
	var shares []record.Share
	for c := range next {
		s := record.Share{Category: c, InputTokens: in[c], CacheWrite5mTokens: w5[c], CacheWrite1hTokens: w1[c], CacheReadTokens: readMix[c]}
		if s.InputTokens+s.CacheWrite5mTokens+s.CacheWrite1hTokens+s.CacheReadTokens > 0 {
			shares = append(shares, s)
		}
	}
	sort.Slice(shares, func(i, j int) bool { return shares[i].Category < shares[j].Category })
	return shares
}

// apportion splits total across categories in proportion to weights, using
// largest remainders so the parts always sum exactly to total.
func apportion(total int64, weights map[record.Category]int64) map[record.Category]int64 {
	out := map[record.Category]int64{}
	w := sum(weights)
	if total == 0 {
		return out
	}
	if w == 0 {
		out[record.Development] = total
		return out
	}
	type rem struct {
		c record.Category
		r int64
	}
	var rems []rem
	var given int64
	for c, n := range weights {
		if n <= 0 {
			continue
		}
		out[c] = total * n / w
		given += out[c]
		rems = append(rems, rem{c, total * n % w})
	}
	sort.Slice(rems, func(i, j int) bool {
		if rems[i].r != rems[j].r {
			return rems[i].r > rems[j].r
		}
		return rems[i].c < rems[j].c
	})
	for i := int64(0); i < total-given; i++ {
		out[rems[i].c]++
	}
	return out
}

func sum(m map[record.Category]int64) int64 {
	var t int64
	for _, n := range m {
		if n > 0 {
			t += n
		}
	}
	return t
}

func copyMix(m map[record.Category]int64) map[record.Category]int64 {
	out := make(map[record.Category]int64, len(m))
	for c, n := range m {
		out[c] = n
	}
	return out
}

func orDevelopment(c record.Category) record.Category {
	if c == "" {
		return record.Development
	}
	return c
}
