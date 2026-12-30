// Package chain links blocks, measures their work and ranks competing
// branches.
package chain

import (
	"errors"
	"fmt"

	"galben.org/node/internal/block"
)

// CheckLinks checks a nonempty chain against the configured genesis hash.
// It verifies consecutive heights from zero, parent links and header hashes.
// It does not validate block bodies or state transitions.
func CheckLinks(blocks []*block.Block, genesis [block.HashSize]byte) error {
	if len(blocks) == 0 {
		return errors.New("empty chain")
	}
	for i, b := range blocks {
		if b == nil || b.Header.Height != uint64(i) {
			return fmt.Errorf("invalid height at index %d", i)
		}
		if i == 0 && b.Hash != genesis {
			return errors.New("unexpected genesis")
		}
		if i > 0 && b.Header.PreviousBlockHash != blocks[i-1].Hash {
			return fmt.Errorf("parent mismatch at height %d", i)
		}
		if err := b.CheckHash(); err != nil {
			return fmt.Errorf("height %d: %w", i, err)
		}
	}
	return nil
}
