# Lab Notes - Chapter 02

## Lab purpose

This lab is not about proving that worker pools are always faster. It is about showing that architecture must define concurrency behavior intentionally.

## Suggested experiment

1. Run the benchmarks with the default job count.
2. Increase the job count in `workload_test.go`.
3. Change worker count from 4 to 16 and 64.
4. Observe runtime, allocations, and stability.

## Discussion points

- Unbounded concurrency may complete quickly for small local workloads but can overload downstream systems in production.
- Bounded concurrency gives the architect a control point.
- Context cancellation must be checked both while sending work and while processing work.
- Benchmarks should be interpreted with production context, not as isolated truth.
