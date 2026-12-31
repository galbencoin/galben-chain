# galben-chain

Provides cumulative work calculation and branch ranking.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/chain`).

## Features

- Per-block and accumulated work calculation
- Branch ranking

## Work and selection

`BlockWork` calculates `floor(2^576 / target)`, which is the expected number
of hashes with 64 fractional bits. `AccumulatedWork` adds it to the work of
the parent. Genesis has zero work.

Selection applies these criteria in order:

1. More accumulated work, even with a lower height.
2. Greater height.
3. The active tip.
4. Local arrival order between blocks with the same parent, or the order in
   which branches became eligible in other cases.

`Better` compares two branches. It is not transitive for every input, so do
not use it for sorting.

## Node integration

The node selects blocks in these places:

- `galben-validation/pending.go` (`best`) ranks eligible siblings by work and then arrival order.
- `galben-ledger/pending.go` (`restoreLocals`) uses the same sibling priority when the recovery budget is limited.
- `galben-ledger/branch.go` calls `Better` to compare a candidate with the active tip. The active tip wins when work and height match.

## Flow

```text
validated header -> BlockWork -> AccumulatedWork -> Rank
Rank of the candidate + Rank of the active tip -> Better -> keep the tip or reorganize
```

## Ports and adapters

The module has no interfaces and keeps no state. Callers describe each tip with
a `Rank` value, so the selection rules do not depend on how blocks are stored.

| Module | Relation |
| --- | --- |
| `galben-poas-pow` | Imported for the hash size and work constants |
| `galben-state` | `AccumulatedWork` for each new view |
| `galben-storage-disk` | `BlockWork` for its index, and `Better` to order stored tips |
| `galben-validation` | `Better` to decide which pending block to displace |
| `galben-ledger` | `Better` to compare a candidate with the active tip |

## Example

Save this as `example_test.go` in this directory and run `go test -run Example`.

```go
package chain_test

import (
	"fmt"
	"math/big"

	"galben.org/node/internal/chain"
)

func Example() {
	active := chain.Rank{Work: big.NewInt(100), Height: 9, Active: true}
	tied := chain.Rank{Work: big.NewInt(100), Height: 9, Parent: [64]byte{1}}
	heavier := chain.Rank{Work: big.NewInt(101), Height: 8, Parent: [64]byte{2}}

	fmt.Println(chain.Better(tied, active))
	fmt.Println(chain.Better(heavier, active))
	// Output:
	// false
	// true
}
```

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The Galben module versions pinned in `go.mod`, from the module cache or a configured proxy. To work on several modules together, add their sibling checkouts to a local Go workspace.

## Build

This is a library, so `go build` only checks that it compiles. Build it once
for each profile:

```sh
go build ./...
go build -tags=testnet ./...
```

## Testing

Run both build profiles from this directory. A local workspace with the
required modules is used automatically if it exists.

```sh
go test ./...
go test -tags=testnet ./...
```

To test local changes in sibling modules, run the following
from `galben-chain` in a POSIX shell. The temporary workspace leaves any
existing `go.work` untouched.

```sh
(
    set -eu
    root=$(cd .. && pwd -P)
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT
    cd "$tmp"
    unset GOWORK
    go work init "$root/galben-chain" "$root/galben-monetary" "$root/galben-poas-pow"
    export GOWORK="$PWD/go.work"
    cd "$root/galben-chain"
    go test ./...
    go test -tags=testnet ./...
)
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
