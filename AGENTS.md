# Working on hurl_demo

- Keep the demo local, in memory, and easy to run with the Go version in `go.mod`.
- Exercise HTTP behavior in `tests/*.hurl`. Use Go tests for edge cases such as malformed requests.
- Run the checks in [CONTRIBUTING.md](CONTRIBUTING.md) before pushing.
- Keep the auto-merge job checkout-free. Coordinate CI job renames with the required checks on `main`.
