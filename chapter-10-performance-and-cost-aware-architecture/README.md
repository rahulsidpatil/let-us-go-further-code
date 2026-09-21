# Chapter 10: Performance and Cost-Aware Architecture

This fixture compares direct catalog aggregation with an immutable precomputed
index. It demonstrates repeatable benchmarking, not a universal performance
claim. Run `go test -race ./...` and `go test -run '^$' -bench . -benchmem -count 5`.
