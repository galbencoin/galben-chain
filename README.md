# galben-chain

Provides blockchain linking, cumulative work calculation and branch selection.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/chain`).

## Features

- Block link validation
- Per-block and accumulated work calculation
- Branch ranking and selection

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
not use it for sorting. Use `Choose` to select from a set.

## Node integration

`CheckLinks` is a standalone structural check. The node validates blocks
through its own pipeline and does not call this helper.

`Choose` is the reference for selecting from a set of eligible tips. The
node handles these decisions separately instead of calling `Choose` directly.

- `galben-validation/pending.go` (`best`) ranks eligible siblings by work and then arrival order.
- `galben-ledger/pending.go` (`restoreLocals`) uses the same sibling priority when the recovery budget is limited.
- `galben-ledger/branch.go` calls `Better` to compare a candidate with the active tip. The active tip wins when work and height match.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The Galben module versions pinned in `go.mod`, from the module cache or a configured proxy. To work on several modules together, add their sibling checkouts to a local Go workspace.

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
    go work init "$root/galben-chain" "$root/galben-block" "$root/galben-crypto" \
        "$root/galben-identity" "$root/galben-monetary" "$root/galben-poas-asr" \
        "$root/galben-poas-pos" "$root/galben-poas-pow" "$root/galben-protocol" \
        "$root/galben-transaction"
    export GOWORK="$PWD/go.work"
    cd "$root/galben-chain"
    go test ./...
    go test -tags=testnet ./...
)
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
