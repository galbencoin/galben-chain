// Ranking of competing tips, including ties and cycles that are not
// transitive.

package chain

import (
	"math/big"
	"testing"
)

func TestEligibleOrder(t *testing.T) {
	a := Rank{Work: big.NewInt(8), Height: 8, Active: true}
	b := Rank{Work: big.NewInt(8), Height: 8, LocalOrder: 3, EligibleOrder: 1}
	c := b
	c.LocalOrder = 2
	c.EligibleOrder = 3
	d := b
	d.Parent[0] = 1
	d.EligibleOrder = 2
	if !Better(a, b) || !Better(a, c) || !Better(a, d) || !Better(d, c) || !Better(c, b) {
		t.Fatal("tie order")
	}
	b.Work = big.NewInt(9)
	if !Better(b, a) {
		t.Fatal("equal height work comparison")
	}
	b.Work = big.NewInt(8)
	b.Height = 9
	if !Better(b, a) {
		t.Fatal("height")
	}
	c.Work = big.NewInt(9)
	c.Height = 2
	if !Better(c, a) || !Better(c, b) {
		t.Fatal("work")
	}
}

func TestActivePreference(t *testing.T) {
	active := Rank{Work: big.NewInt(8), Height: 8, Active: true, LocalOrder: 9, EligibleOrder: 9}
	other := Rank{Work: big.NewInt(8), Height: 8, LocalOrder: 1, EligibleOrder: 1}
	for _, parent := range []byte{0, 1} {
		other.Parent[0] = parent
		if !Better(active, other) || Better(other, active) {
			t.Fatalf("active tip lost against parent %d", parent)
		}
	}
}

func TestPreferenceCycle(t *testing.T) {
	a := Rank{Work: big.NewInt(8), Height: 8, LocalOrder: 2, EligibleOrder: 3}
	b := Rank{Work: big.NewInt(8), Height: 8, LocalOrder: 3, EligibleOrder: 1}
	c := Rank{Work: big.NewInt(8), Height: 8, Parent: [64]byte{1}, LocalOrder: 2, EligibleOrder: 2}
	if !Better(a, b) || !Better(b, c) || !Better(c, a) {
		t.Fatal("expected cyclic pairwise preferences")
	}
}
