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
