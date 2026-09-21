# Checkout Architecture Drivers

## Business context
The e-commerce platform must support reliable checkout during high-traffic sale events.

## Business goals
1. Increase successful checkout completion.
2. Reduce duplicate orders and payment confusion.
3. Improve support team's ability to investigate failed orders.
4. Allow the engineering team to release checkout improvements safely.

## Quality attribute scenarios
| Attribute | Scenario | Measure |
|---|---|---|
| Performance | Customer submits order during expected sale traffic | P95 initial response within agreed target |
| Reliability | Notification system is unavailable | Order creation still completes and notification is retried later |
| Consistency | Customer retries the same order request | Only one order is created for one idempotency key |
| Observability | Support investigates failed checkout | Correlation ID traces order, payment, inventory, and notification activity |
| Security | Customer creates an order | Customer can create orders only for their own account |

## Constraints
- Existing payment provider must be used for first release.
- PostgreSQL is the primary order store.
- Deployment target is Kubernetes.

## Assumptions
- Sale traffic will be significantly higher than normal traffic.
- Customers can tolerate delayed email notification if on-screen order status is clear.
- The platform team can provide basic dashboards and alerts before launch.

## Risks
- Payment succeeds but order state update fails.
- Retry behavior creates duplicate orders without idempotency.
- Database becomes a bottleneck during sale traffic.
- Support cannot investigate failures without correlation IDs.

## Open questions
- What exact P95 latency target is acceptable?
- What payment states must be visible to customers?
- What is the manual reconciliation process during incidents?
- What traffic profile should be used for load testing?
