// Batch worker template for tpt-microlog (Go).
//
// Once tpt-log-go is tagged and published, `go mod tidy` resolves it from the
// module proxy. Until then, build with dev.mod (see README.md), which points at
// a local checkout.
module example.com/my-worker

go 1.22

require github.com/tpt-solutions/tpt-microlog/tpt-log-go v0.1.0
