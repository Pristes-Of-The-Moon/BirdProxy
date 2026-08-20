\# BirdProxy



BirdProxy is a session-aware, policy-driven forward proxy and network

observability platform written in Go.



The project explores high-performance proxy infrastructure from the socket

layer upward, including connection lifecycle management, HTTP CONNECT,

SOCKS5, upstream routing, sticky sessions, health scoring, observability,

packet capture, and controlled TLS debugging.



\## Current Status



Early development.



Current milestone:



\- \[ ] TCP listener

\- \[ ] TCP bidirectional relay

\- \[ ] TCP half-close handling

\- \[ ] connection timeouts

\- \[ ] graceful shutdown

\- \[ ] connection accounting

\- \[ ] integration tests



\## Planned Protocols



\- Raw TCP

\- UDP relay

\- HTTP/1.1 forward proxy

\- HTTPS CONNECT

\- SOCKS5

\- DNS proxy

\- HTTP/2

\- HTTP/3 / QUIC later



\## Design Principles



1\. Correct connection lifecycle before protocol complexity.

2\. Sessions are first-class objects.

3\. Observability is built into the data plane.

4\. Routing decisions are policy-driven.

5\. Security-sensitive features are explicit and opt-in.

6\. Every major architectural decision is documented.

7\. Performance claims must be benchmarked.



\## Project Structure



```text

cmd/birdproxy/

internal/

&#x20; transport/

&#x20; protocol/

&#x20; session/

&#x20; routing/

&#x20; upstream/

&#x20; policy/

&#x20; metrics/

&#x20; capture/

&#x20; tlsinspect/

docs/

tests/

benchmarks/

deployments/

```

