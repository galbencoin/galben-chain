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

func Better(a, b Rank) bool {
	if cmp := a.Work.Cmp(b.Work); cmp != 0 {
		return cmp > 0
	}
	if a.Height != b.Height {
		return a.Height > b.Height
	}
	if a.Active != b.Active {
		return a.Active
	}
	if a.Parent == b.Parent {
		return a.LocalOrder < b.LocalOrder
	}
	return a.EligibleOrder < b.EligibleOrder
}

// Choose resolves sibling ties before comparing branches with different parents.
func Choose(ranks []Rank) int {
	best := -1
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
