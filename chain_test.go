// Work of one block and accumulated work.

package chain

import (
	"math/big"
	"testing"
)

func TestAccumulatedWork(t *testing.T) {
	zero, err := AccumulatedWork(nil, 0, [64]byte{})
	if err != nil || zero.Sign() != 0 {
		t.Fatal(zero, err)
	}
	if _, err := BlockWork(1, [64]byte{}); err == nil {
		t.Fatal("zero target")
	}
	w, err := AccumulatedWork(zero, 1, [64]byte{128})
	if err != nil || w.Cmp(new(big.Int).Lsh(big.NewInt(1), 65)) != 0 || zero.Sign() != 0 {
		t.Fatal(w, err)
	}
	parent := new(big.Int).Set(w)
	total, err := AccumulatedWork(w, 2, [64]byte{128})
	want := new(big.Int).Lsh(big.NewInt(1), 66)
	if err != nil || total.Cmp(want) != 0 || w.Cmp(parent) != 0 {
		t.Fatal(total, w, err)
	}
	sibling, err := AccumulatedWork(w, 2, [64]byte{64})
	if err != nil || sibling.Cmp(new(big.Int).Add(parent, want)) != 0 {
		t.Fatal(sibling, err)
	}
	sibling.SetInt64(0)
	if w.Cmp(parent) != 0 || total.Cmp(want) != 0 {
		t.Fatal("shared work between branches")
	}
}

func TestBlockWorkPrecision(t *testing.T) {
	one := big.NewInt(1)
	maxTarget := new(big.Int).Lsh(one, 512)
	maxTarget.Sub(maxTarget, one)
	scale := new(big.Int).Lsh(one, 576)
	for _, n := range []*big.Int{one, big.NewInt(3), maxTarget} {
		var target [64]byte
		n.FillBytes(target[:])
		w, err := BlockWork(1, target)
		if err != nil {
			t.Fatal(n, err)
		}
		lower := new(big.Int).Mul(w, n)
		upper := new(big.Int).Add(lower, n)
		if lower.Cmp(scale) > 0 || upper.Cmp(scale) <= 0 {
			t.Fatalf("target %v: incorrect work %v", n, w)
		}
	}
}

func TestWorkInputs(t *testing.T) {
	target := [64]byte{128}
	if _, err := BlockWork(0, target); err == nil {
		t.Fatal("nonzero genesis target")
	}
	zero := new(big.Int)
	if w, err := AccumulatedWork(zero, 0, [64]byte{}); err != nil || w.Sign() != 0 {
		t.Fatal(w, err)
	}
	if _, err := AccumulatedWork(big.NewInt(1), 0, [64]byte{}); err == nil {
		t.Fatal("inherited genesis work")
	}
	if _, err := AccumulatedWork(nil, 1, target); err == nil {
		t.Fatal("nil parent work")
	}
	if _, err := AccumulatedWork(big.NewInt(-1), 1, target); err == nil {
		t.Fatal("negative parent work")
	}
	if _, err := AccumulatedWork(zero, 1, [64]byte{}); err == nil {
		t.Fatal("zero target after genesis")
	}
}
