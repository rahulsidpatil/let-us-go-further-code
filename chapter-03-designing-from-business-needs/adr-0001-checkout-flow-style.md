# ADR-0001: Choose Initial Checkout Flow Style

## Status
Proposed

## Context
The capstone e-commerce system must support reliable checkout during high-traffic events. Payment provider latency and notification failures should not create duplicate orders or confusing customer experience.

## Decision
For the first architecture iteration, use a hybrid checkout flow: attempt payment authorization synchronously within a short timeout, store clear order state, and move non-critical actions such as notification to asynchronous processing.

## Consequences
### Positive
- Customer receives a quick initial result when dependencies are healthy.
- Notification does not block order creation.
- Order state can represent pending or failed payment scenarios.
- Future event-driven design can grow from this boundary.

### Negative
- Order state machine becomes more important.
- More tests are required for partial failure cases.
- Observability must cover both synchronous and asynchronous parts.

## Alternatives Considered
1. Fully synchronous checkout.
2. Fully asynchronous checkout.
3. Modular monolith first, microservices later.

## Follow-Up Work
- Define order state transitions.
- Define idempotency behavior.
- Define payment error classification.
- Define notification retry policy.
