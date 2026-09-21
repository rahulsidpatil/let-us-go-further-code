# Chapter 04 - Microservices and Event-Driven Design

Run `go test ./...`. The in-memory consumer rejects incomplete envelopes before
schema gating and duplicate suppression. It is intentionally not durable: in
production the business effect and processed-event record need one transaction
or an idempotent downstream operation.
