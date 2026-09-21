# Chapter 14 Companion

This standard-library Go module demonstrates a bounded AI gateway with a deterministic fake model and an in-memory retriever. No external model, public-cloud account, vector database, or network service is required.

Run:

```sh
go test -race ./...
go vet ./...
```

The example validates deadlines, concurrency, retrieval scope, citations, tool allowlists, step budgets, and human-approval boundaries. It is an architecture teaching fixture, not a production AI platform or a claim about any model provider.
