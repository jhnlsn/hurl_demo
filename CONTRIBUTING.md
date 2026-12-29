# Contributing

Use Go 1.27.5 or later and Hurl (CI uses 8.1.0). Run these checks from the repository root.

```sh
gofmt -w *.go
go mod tidy -diff
go vet ./...
go test -race ./...
go build ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

Start a fresh server with `go run .` and run `hurl --test tests/*.hurl` in another terminal.
For workflow changes, also run `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12`.

Open a PR against `main` with a conventional title such as `fix(api): reject invalid item IDs`.
Keep work in draft to hold auto-merge. Only ready PRs from the verified `jhnlsn` account
on this repository's own branches qualify for automatic squash merging. Forks, bots,
and other authors need a manual merge after the same required checks pass.
