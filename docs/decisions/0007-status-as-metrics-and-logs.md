---
status: accepted
date: 2026-12-10
decided-in: RFC 14 in the first backlog, narrowed by https://github.com/RemkoMolier/certsync/issues/7
---

# 0007: Expose status as metrics in a file and as structured logs

## Context and problem

Let's Encrypt [stopped its expiry emails](https://letsencrypt.org/2025/06/26/expiration-notification-service-has-ended.html) on 4 June 2025, so nothing warns of a stuck renewal unless certsync's own status shows it. How does certsync expose its status, in a structured form that common monitoring reads?

## Decision drivers

- certsync never listens ([SEC-17](../standards/security-review.md#network)).
- A standard, structured format that existing monitoring already reads.
- Few or no dependencies.

## Options considered

1. Metrics in the Prometheus text format, written to a file for node_exporter's textfile collector, plus structured logs as JSON lines through Go's `log/slog`.
2. The same metrics on an HTTP endpoint.
3. OpenTelemetry metrics, pushed over OTLP.
4. Email from certsync.

## Decision

Chosen: option 1. The [status and logs standard](../standards/status-and-logs.md) sets the format, the metric names and the log fields.

What to alert on, and when, is the operator's monitoring, not certsync's. The repository will ship example alert rules, each with a runbook, as documentation.

### Consequences

- Good: no listener, and the same pipeline as the host's other metrics.
- Good: logs need no dependency, since `log/slog` is in the standard library.
- Bad: metrics need node_exporter, or something else that reads the file.
- Bad: journald keeps each JSON line as its message without parsing it, so `journalctl -p` can't filter on certsync's log levels; a log shipper that parses JSON, such as Loki's, can.

## Options compared

- HTTP endpoint: ruled out by SEC-17.
- OpenTelemetry: needs a collector to push to, and its SDK is large. It can come later, if someone needs it, through an RFC.
- Email: mail setup on every host, and alerts without history.
