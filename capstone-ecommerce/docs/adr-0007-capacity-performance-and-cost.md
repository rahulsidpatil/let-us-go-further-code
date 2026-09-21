# ADR-0007: Capacity, Performance, and Cost

Status: proposed

## Decision

Size the capstone from representative workload and user objectives. Plan below
the measured saturation knee, include replica loss and deployment overlap, and
cap autoscaling by database connections and Payment quota. Container requests,
limits, Go memory policy, cache capacity, and scaling signals require recorded
benchmark, profile, load, and soak evidence.

## Consequences

CPU alone is not a universal scaling signal. Every material optimization must
improve a user, resilience, or unit-cost objective and retain correctness.
Capacity records expire when workload, data, runtime, quotas, or topology
change.
