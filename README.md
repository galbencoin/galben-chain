# galben-chain

Provides blockchain linking, cumulative work calculation and branch selection.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/chain`).

## Features

- Block link validation
- Per-block and accumulated work calculation
- Branch ranking and selection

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
- The related Galben modules in sibling directories, using the shared Go workspace.

## Testing

If you already have a shared workspace with the required modules, run
`go test ./...` from this directory.

To test a fresh checkout with local sibling modules, run the following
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
