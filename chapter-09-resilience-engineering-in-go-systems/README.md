# Chapter 9: Resilience Engineering in Go Systems

This fixture demonstrates a context-aware bounded retry policy and a bounded
concurrency gate. It omits production circuit-breaker persistence, telemetry,
and distributed idempotency. Run `go test -race ./...`.
