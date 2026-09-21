# ADR-0002: Define Checkout Boundaries and Communication

## Status
Proposed

## Context
ADR-0001 selected a hybrid checkout flow. The design now needs ownership and
communication boundaries that preserve a fast customer response without making
notification availability part of order confirmation.

## Decision
Order owns order lifecycle, Payment owns provider operations and reconciliation,
and Notification owns delivery. Order first persists a pending order with stable
request and payment-operation identifiers, then calls Payment synchronously with
a bounded deadline. Payment durably records its result under that operation ID.
Order commits the confirmed transition and an `OrderConfirmed` outbox record in
one transaction. A separately identified relay publishes the outbox record, and
Notification consumes the event idempotently.

Keep these responsibilities as enforceable modules until independent team
ownership, deployment, scale, or security requirements justify additional
services. Contracts must not depend on another boundary's private tables.

## Consequences

- The normal payment result remains available in the customer request.
- Notification can fail and recover independently.
- Outbox relay, duplicate delivery, schema evolution, and consumer lag become
  explicit operational responsibilities.
- Authorization success followed by Order failure requires reconciliation or
  explicit compensation; the outbox does not solve that cross-service gap.
- Process extraction remains an evidence-based later decision.
