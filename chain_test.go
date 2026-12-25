package chain

import (
	"math/big"
	"testing"

	"galben.org/node/internal/block"
)

func TestLinksAndWork(t *testing.T) {
	g := &block.Block{Header: block.Header{Version: 1}}
	g.Hash, _ = g.Header.Hash()
	b := &block.Block{Header: block.Header{Version: 1, Height: 1, PreviousBlockHash: g.Hash}}
	b.Hash, _ = b.Header.Hash()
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
	b.Hash, _ = b.Header.Hash()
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
	total, err := AccumulatedWork(w, 2, [64]byte{128})
	if err != nil || total.BitLen() != 67 || w.BitLen() != 66 {
		t.Fatal(total, err)
	}
}
