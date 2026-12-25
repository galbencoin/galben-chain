# galben-chain

Provides blockchain linking, cumulative work calculation and branch selection.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/chain`).

## Features

- Block link validation
- Per-block and accumulated work calculation
- Branch ranking and selection

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The related Galben modules in sibling directories, using the shared Go workspace.

## Testing

Run from this repository directory:

```sh
go test ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
