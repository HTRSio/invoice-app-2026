# Contributing

This is a personal practice project, so it isn't looking for new features. If you find a bug, you're welcome to open an [issue](https://github.com/HTRSio/invoice-app-2026/issues) with the steps to reproduce it and what you expected to happen instead.

Found a bug in the framework itself? Report it to [Laravel for Go](https://github.com/laravel/go-framework/issues).

## Before you commit

```sh
gofmt -l .
go vet ./...
go test ./...
npm run check
npm run build
```

`gofmt` prints the files that need formatting, so no output is good. `npm run check:fix` repairs most of what `npm run check` reports.

The conventions for this codebase are in [AGENTS.md](AGENTS.md).
