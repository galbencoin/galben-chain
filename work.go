package chain

import (
	"errors"
	"math/big"

	"galben.org/node/internal/poas/pow"
)

// BlockWork returns the expected number of hashes to reach target, with 64
// fractional bits. Genesis has a zero target and contributes no work.
func BlockWork(height uint64, target [pow.HashSize]byte) (*big.Int, error) {
	n := new(big.Int).SetBytes(target[:])
	if height == 0 && n.Sign() == 0 {
		return new(big.Int), nil
	}
	if height == 0 || n.Sign() == 0 {
		return nil, errors.New("invalid target for height")
	}
	scale := new(big.Int).Lsh(big.NewInt(1), pow.HashBits+pow.WorkPrecisionBits)
	return scale.Quo(scale, n), nil
}

// AccumulatedWork leaves the parent's value available to sibling branches.
func AccumulatedWork(parent *big.Int, height uint64, target [pow.HashSize]byte) (*big.Int, error) {
	if height == 0 {
		if parent != nil && parent.Sign() != 0 {
			return nil, errors.New("genesis cannot inherit work")
		}
		return BlockWork(height, target)
	}
	if parent == nil || parent.Sign() < 0 {
		return nil, errors.New("invalid parent work")
	}
	w, err := BlockWork(height, target)
	if err != nil {
		return nil, err
	}
	return w.Add(w, parent), nil
}
