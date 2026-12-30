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
	if Choose([]Rank{b, c, d, a}) != 3 || Choose([]Rank{b, c, d}) != 2 || Choose([]Rank{b, c}) != 1 {
		t.Fatal("tie order")
	}
	b.Work = big.NewInt(9)
	if Choose([]Rank{a, b}) != 1 {
		t.Fatal("equal height work comparison")
	}
	b.Work = big.NewInt(8)
	b.Height = 9
	if Choose([]Rank{a, b}) != 1 {
		t.Fatal("height")
	}
	c.Work = big.NewInt(9)
	c.Height = 2
	if Choose([]Rank{a, b, c}) != 2 || Choose([]Rank{{}}) != -1 {
		t.Fatal("work")
	}
}

func TestActivePreference(t *testing.T) {
	active := Rank{Work: big.NewInt(8), Height: 8, Active: true, LocalOrder: 9, EligibleOrder: 9}
	other := Rank{Work: big.NewInt(8), Height: 8, LocalOrder: 1, EligibleOrder: 1}
	for _, parent := range []byte{0, 1} {
		other.Parent[0] = parent
		if !Better(active, other) || Better(other, active) || Choose([]Rank{other, active}) != 1 {
			t.Fatalf("active tip lost against parent %d", parent)
		}
	}
}

func TestChooseCycle(t *testing.T) {
	a := Rank{Work: big.NewInt(8), Height: 8, LocalOrder: 2, EligibleOrder: 3}
	b := Rank{Work: big.NewInt(8), Height: 8, LocalOrder: 3, EligibleOrder: 1}
	c := Rank{Work: big.NewInt(8), Height: 8, Parent: [64]byte{1}, LocalOrder: 2, EligibleOrder: 2}
	if !Better(a, b) || !Better(b, c) || !Better(c, a) {
		t.Fatal("expected cyclic pairwise preferences")
	}
	for i, ranks := range [][]Rank{
		{a, b, c}, {a, c, b}, {b, a, c},
		{b, c, a}, {c, a, b}, {c, b, a},
		{{}, a, {}, b, {}, c, {}},
	} {
		idx := Choose(ranks)
		if idx < 0 || idx >= len(ranks) || ranks[idx] != c {
			t.Fatalf("case %d: expected c, got index %d", i, idx)
		}
	}
}

func TestChooseTiesAndMissingWork(t *testing.T) {
	if Choose(nil) != -1 || Choose([]Rank{{}, {}}) != -1 {
		t.Fatal("no eligible tip")
	}
	a := Rank{Work: big.NewInt(8), Height: 8}
	b := a
	b.Parent[0] = 1
	if Choose([]Rank{{}, a, a}) != 1 || Choose([]Rank{{}, a, b}) != 1 {
		t.Fatal("expected first eligible tip on a tie")
	}
}
