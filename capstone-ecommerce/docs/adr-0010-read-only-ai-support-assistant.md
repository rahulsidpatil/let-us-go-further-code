# ADR-0010 Introduce a Read-Only Grounded Support Assistant

Status: proposed

## Context

Support agents need to explain pending payment outcomes using current order state and approved policy. Order remains authoritative, tenant isolation is mandatory, and the core support view must work without AI.

## Decision

Introduce an authenticated read-only assistant behind a Go-owned orchestration boundary. Retrieval applies authorization before context construction. Answers require valid citations. Mutating tools are disabled. The system falls back to the ordinary support view.

## Alternatives

- Improve the deterministic support view only.
- Add lexical search over approved policy without generation.
- Permit generated explanations plus autonomous refund or cancellation tools.

## Consequences

The design adds provider, retrieval, evaluation, privacy, security, latency, cost, and operational dependencies. It may reduce handling effort. It cannot change order state or resolve an unknown payment outcome.

## Validation and Revisit Triggers

Require tenant-isolation, citation, injection, failure, load, support-user, rollback, and cost evidence before acceptance. Revisit for any model, prompt, index, policy, tool, user population, or consequence change.
