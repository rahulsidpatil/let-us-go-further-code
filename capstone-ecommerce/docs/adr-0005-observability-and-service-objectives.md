# ADR-0005: Observability and Service Objectives

Status: proposed

## Decision

Define a vendor-neutral evidence contract for checkout. Use bounded operation
and outcome dimensions, structured restricted state logs, standards-compatible
trace propagation, event and causation identities, and separate indicators for
checkout decision and fulfillment freshness. Telemetry export is bounded and
must not block order truth. Alerts are tied to objective consumption and have
owners and exercised runbooks.

## Consequences

Metric labels cannot contain order, customer, raw path, trace, or error text.
Telemetry schemas and SLI queries are reviewed artifacts. Durable state remains
the final evidence when trace sampling or a telemetry backend loses data.
