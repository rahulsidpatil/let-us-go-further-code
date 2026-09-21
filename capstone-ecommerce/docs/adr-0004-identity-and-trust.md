# ADR-0004: Define Identity and Trust Boundaries

## Status
Proposed

## Context
Public requests, workload calls, events, databases, and delivery automation cross
different trust boundaries. Network location alone is not proof of identity.

## Decision
The order API accepts OAuth access tokens only from the configured issuer and for
its exact audience. A maintained library verifies signature, allowed algorithm,
token type, time, and claims. Domain code enforces customer-to-order ownership.

Order, Payment, Notification, the outbox relay, and delivery automation use
distinct least-privilege identities. Secrets are supplied at runtime through the
approved secret store. Default-deny network policy is opened only for documented
flows, while application authentication remains mandatory.

## Consequences

- Key rotation, secret rotation, and identity-provider outage behavior require
  tests and runbooks.
- Broker, database, and telemetry permissions can be audited per workload.
- Security policy becomes part of release evidence and domain tests.
