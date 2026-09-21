# Chapter 11 Companion

This module demonstrates structural validation for a small architecture documentation set. It does not judge whether a decision is correct or whether prose accurately describes production.

Run:

```sh
go test -race ./...
```

The `docset` package checks required ADR metadata, unique artifact identifiers, known links, ownership, and current-artifact authority. The tests model the capstone documentation index described in Chapter 11.
