// Parent links, work of one block and accumulated work.

package chain

import (
	"math/big"
	"testing"

	"galben.org/node/internal/block"
)

func setTestHash(t *testing.T, b *block.Block) {
	t.Helper()
	hash, err := b.Header.Hash()
	if err != nil {
		t.Fatal(err)
	}
	b.Hash = hash
}

func TestLinksAndWork(t *testing.T) {
	g := &block.Block{Header: block.Header{Version: 1}}
	setTestHash(t, g)
	b := &block.Block{Header: block.Header{Version: 1, Height: 1, PreviousBlockHash: g.Hash}}
	setTestHash(t, b)
	blocks := []*block.Block{g, b}
	if err := CheckLinks(blocks, g.Hash); err != nil {
		t.Fatal(err)
	}
	if CheckLinks(blocks, b.Hash) == nil {
		t.Fatal("wrong network")
	}
	b.Hash[0] ^= 1
	if CheckLinks(blocks, g.Hash) == nil {
		t.Fatal("tampered hash")
	}
	b.Header.PreviousBlockHash[0] ^= 1
	setTestHash(t, b)
	if CheckLinks(blocks, g.Hash) == nil {
		t.Fatal("broken link")
	}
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

func TestInvalidLinks(t *testing.T) {
	g := &block.Block{Header: block.Header{Version: 1}}
	setTestHash(t, g)
	b := &block.Block{Header: block.Header{Version: 1, Height: 2, PreviousBlockHash: g.Hash}}
	setTestHash(t, b)
	if CheckLinks(nil, g.Hash) == nil {
		t.Fatal("empty chain")
	}
	if CheckLinks([]*block.Block{nil}, g.Hash) == nil {
		t.Fatal("nil genesis")
	}
	if CheckLinks([]*block.Block{g, nil}, g.Hash) == nil {
		t.Fatal("nil block")
	}
	if CheckLinks([]*block.Block{g, b}, g.Hash) == nil {
		t.Fatal("skipped height")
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
