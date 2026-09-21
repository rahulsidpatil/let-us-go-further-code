# Chapter 13 Companion

This module models an evidence gate for AI-assisted architecture work. It does not call a model or claim that automated checks establish architectural correctness.

Run:

```sh
go test -race ./...
go vet ./...
```

The `reviewgate` package rejects unsupported claims, unresolved high-impact uncertainty, missing validation, and decisions without an accountable human approver. The fixtures let readers exercise the workflow without sending repository content to an external service.
