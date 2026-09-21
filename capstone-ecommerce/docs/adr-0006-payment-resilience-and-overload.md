# ADR-0006: Payment Resilience and Overload Control

Status: proposed

## Decision

Persist payment-pending state and a stable authorization identity before the
remote attempt. Bound deadlines, retries, backoff, retry budget, and fleet
concurrency. Treat a lost response after dispatch as ambiguous and resolve it
through durable reconciliation. Isolate payment capacity from status reads and
other work. Use explicit overload rejection or the approved pending contract.

## Consequences

A timeout is not reported as a decline. Scaling Order cannot exceed Payment or
database limits. Termination, duplicate delivery, poison events, and recovery
backlog require tested, observable paths.
