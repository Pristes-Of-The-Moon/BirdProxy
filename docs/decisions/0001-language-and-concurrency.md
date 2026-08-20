# ADR-0001: Go and Initial Concurrency Model

Status: Accepted

## Context

BirdProxy requires high-throughput network I/O, strong concurrency,
simple deployment, good observability and rapid development.

## Decision

BirdProxy will initially use Go.

The initial TCP architecture uses a goroutine-per-connection model with
two relay directions:

client -> upstream
upstream -> client

## Why Go

- mature networking standard library
- inexpensive goroutines
- strong concurrency primitives
- race detector
- profiling and benchmarking support
- simple deployment
- strong infrastructure ecosystem

## Rust

Rust remains a future option for isolated components when measurements
show that tighter control of CPU, memory or I/O behavior is justified.

BirdProxy will not adopt Rust merely because it is theoretically faster.

## Python

Python is appropriate for test infrastructure, analysis, automation and
experimentation, but not the primary high-throughput data plane.

## Consequences

The goroutine-per-connection design must be benchmarked.

It is not assumed to scale indefinitely.

Measurements will determine whether a different I/O architecture is
required.
