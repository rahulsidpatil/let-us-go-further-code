# Chapter 02 - Go Internals Every Architect Must Know

This folder contains the companion code for Chapter 02 of *Let Us Go Further!: Designing Cloud-Native Systems with Golang-based Architecture*.

The goal is to demonstrate how Go runtime behavior influences architecture decisions. The examples are intentionally small so readers can run, benchmark, and modify them easily.

## What you will practice

- Comparing unbounded goroutine fan-out with bounded worker pools
- Propagating `context.Context` through workload execution
- Running benchmarks with allocation reporting
- Thinking about runtime signals as architecture inputs

## Run tests

```bash
go test ./...
```

## Run benchmarks

```bash
go test ./... -bench=. -benchmem
```

## Optional: inspect escape analysis

```bash
go build -gcflags='-m' ./...
```

## Architect reflection

After running the benchmarks, answer:

1. Which implementation gives better operational control?
2. What worker count would you start with in a containerized service?
3. Which metrics would you expose before using this design in production?
4. How would this apply to the capstone order service?
