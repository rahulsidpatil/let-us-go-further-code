# Chapter 06 - Data Architectures in Go Systems

Run `go test -race ./...`. The synchronized in-memory copy-on-write model makes
failure atomicity, idempotency, and concurrent access observable without
requiring a database. It is not a database implementation. The SQL file is the
production-oriented schema sketch; a real implementation must use a database
transaction and a relay lease.
