---
status: accepted
date: 2026-12-10
decided-in: RFC 14 in the first backlog
---

# 0008: Report status in files, and alert on stuck renewals

## Context and problem

Let's Encrypt [stopped its expiry emails](https://letsencrypt.org/2025/06/26/expiration-notification-service-has-ended.html) on 4 June 2025. Nothing warns of a stuck renewal unless certsync does. How does certsync report its state without anything connecting to it?

## Decision drivers

- Nothing listens on a port.
- It fits monitoring that is already common.
- Every alert says what to do.

## Options considered

1. A status file in Prometheus text format, for node_exporter's textfile collector.
2. A metrics endpoint on a port.
3. Email from certsync.

## Decision

Chosen: option 1. Both daemons write the file after every run: per certificate, the days to expiry, the last success and the last error; the issuer also counts skipped CSRs. Alerts fire when:

- a certificate is within a third of its lifetime of expiry and not renewed;
- issuer runs have failed for an hour;
- a CSR was skipped.

Every alert has a runbook in `docs/runbooks`.

### Consequences

- Good: no listener, and the same pipeline as other host metrics.
- Bad: it needs node_exporter, or something else that reads the file.

## Options compared

- Metrics endpoint: something would listen, against the security model.
- Email: mail setup on every host, and alerts without history.
