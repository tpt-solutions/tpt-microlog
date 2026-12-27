// Local development: same requirements as go.mod, but resolved from ./tpt-log-go.
// Use with:  go test -modfile=dev.mod ./...
// Copy the tpt-log-go/ folder next to this file first (see README.md).
module example.com/my-worker

go 1.22

require github.com/tpt-solutions/tpt-microlog/tpt-log-go v0.1.0

replace github.com/tpt-solutions/tpt-microlog/tpt-log-go => ./tpt-log-go
