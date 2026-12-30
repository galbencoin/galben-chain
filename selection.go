package chain

import "math/big"

// Rank describes an eligible, fully validated tip. Lower order wins locally.
type Rank struct {
	Work                      *big.Int
	Height                    uint64
	Parent                    [64]byte
	Active                    bool
	LocalOrder, EligibleOrder uint64
}

// Better reports whether a outranks b. Both Work values must be non-nil
// and remain unchanged during the comparison. The ledger compares each
// candidate with the active tip in galben-ledger/branch.go.
// Siblings use LocalOrder and other pairs use EligibleOrder, so preferences
// can be non-transitive. Do not use Better for sorting. Use Choose for a set.
func Better(a, b Rank) bool {
	// More work wins first, regardless of height.
	if cmp := a.Work.Cmp(b.Work); cmp != 0 {
		return cmp > 0
	}
	if a.Height != b.Height {
		return a.Height > b.Height
	}
	// On equal work and height, keep the active tip to avoid pointless
	// reorgs.
	if a.Active != b.Active {
		return a.Active
	}
	if a.Parent == b.Parent {
		return a.LocalOrder < b.LocalOrder
	}
	return a.EligibleOrder < b.EligibleOrder
}

// Choose selects one winner per parent, then compares the winners in input
// order. Ties at either stage keep the first candidate at that stage.
// It skips nil Work values and returns the original index or -1 if none qualify.
// For sibling priority, also review best in galben-validation/pending.go
// and restoreLocals in galben-ledger/pending.go.
func Choose(ranks []Rank) int {
	best := -1
	// First pass: keep the best tip among the children of each parent.
	groups := map[[64]byte]int{}
	for i, r := range ranks {
		if r.Work == nil {
			continue
		}
		j, ok := groups[r.Parent]
		if !ok || Better(r, ranks[j]) {
			groups[r.Parent] = i
		}
	}
	// Second pass: compare the winners. Skip the tips that lost to a sibling.
	for i, r := range ranks {
		if r.Work == nil || groups[r.Parent] != i {
			continue
		}
		if best < 0 || Better(r, ranks[best]) {
			best = i
		}
	}
	return best
}
