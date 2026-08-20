# BirdProxy AI Engineering Context

BirdProxy is a session-aware, policy-driven forward proxy and network
observability platform.

Primary implementation language: Go.

Supporting languages:

- Python for testing, analysis, automation and experimentation.
- Rust for isolated performance-sensitive components only when profiling
  demonstrates a real need.

## Current Milestone

BirdProxy v0.1 — TCP Foundation

Required capabilities:

1. TCP listener
2. TCP forwarding
3. bidirectional relay
4. half-close handling
5. connect timeout
6. idle timeout
7. graceful shutdown
8. connection accounting
9. connection limits
10. integration tests
11. race-detector-clean execution
12. benchmark baseline

## AI Development Rules

AI may assist implementation, review and testing.

The human engineer owns:

- architecture
- protocol behavior
- requirements
- acceptance criteria
- security decisions
- performance decisions

For network code always explain:

- socket ownership
- goroutine ownership
- cancellation behavior
- timeout behavior
- failure paths
- resource limits
- race/leak risks

Do not silently introduce a major dependency or proxy framework.

Do not implement HTTP, SOCKS5, TLS interception or UDP until the TCP
foundation acceptance criteria are satisfied.
