# Capstone Stakeholder Communication Plan

| Audience | What they need to understand | Canonical terms | Owner | Timing |
|---|---|---|---|---|
| Product | pending customer experience, truthfulness, success measures, stop rule | pending, authorized, declined, review required | product owner | decision and rollout |
| Support | status meanings, safe customer language, escalation and capacity | pending, unresolved age, manual review | support owner | before rehearsal and rollout |
| Security | identities, diagnostic fields, access, retention, provider boundary | authorization identity, correlation ID, restricted evidence | security owner | design and material change |
| Platform/operations | gates, quotas, backlog, alerts, recovery and rollout limits | payment gate, retry budget, reconciliation age | operations owner | capacity review and release |
| Go service teams | API and event semantics, state transitions, tests and ownership | `payment_pending`, `payment_unknown`, terminal state | service owners | implementation and compatibility change |
| Leadership/finance | customer and financial exposure, cost, authority and residual risk | business-language mapping to canonical states | decision owner | material decision and exception |

Every communication links the same decision record. Audience tailoring may change detail and emphasis but must not change state meaning, accepted risk, or ownership.
