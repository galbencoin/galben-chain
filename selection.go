// Package chain measures the work of blocks and ranks competing branches.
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
// can be non-transitive. Do not use Better for sorting. For sibling priority,
// also review best in galben-validation/pending.go and restoreLocals in
// galben-ledger/pending.go.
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
