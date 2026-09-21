# ADR-0003: Own Checkout Data and Consistency

## Status
Proposed

## Context
The service boundaries require authoritative data ownership without cross-service
writes. Support and analytics need query-oriented views without coupling to the
order schema.

## Decision
Order owns order and outbox tables; Payment owns provider and reconciliation
records; Notification owns delivery attempts. A PostgreSQL transaction commits
an order transition and its outbox event atomically. Governed events build
reconstructable support and analytics projections. Projection freshness is
visible and monitored.

Distributed checkout recovery uses explicit saga state and business
compensations. Schema changes use expand-and-contract releases.

## Consequences

- Local invariants have a clear transaction boundary.
- Projections may be stale and need lag objectives and rebuild procedures.
- Consumers cannot join private production tables.
- Compensation and reconciliation require durable state and operational owners.
