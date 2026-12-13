---
status: accepted
date: 2026-12-10
decided-in: https://github.com/RemkoMolier/certsync/issues/2
---

# 0008: Run once by default, as a daemon on request

## Context and problem

The issuer and the client may run from cron, from scripts and tests, or as long-running services. How do they run?

## Decision drivers

- Easy to test and to script.
- A new CSR, or a newly published certificate, is picked up without waiting for the next cron slot.
- Renewals happen on time even when nothing changes.

## Options considered

1. Both run once and exit by default; `--daemon` keeps them running.
2. Both are daemons only.
3. Both run once only, from cron or a systemd timer.

## Decision

Chosen: option 1.

- **One run:** the issuer does the whole process and exits when every certificate that needed ordering or renewing is done; the client installs what DNS has for it and exits.
- **`--daemon`:** both keep running and run again periodically, with some random jitter so that hosts don't all ask at once. The issuer also acts within a minute of a change in its CSR folder, and a lock keeps its runs from overlapping. The client tells systemd it is ready (`Type=notify`) after its first pass, unless a failed write left a certificate with nothing usable in place, or, with `--no-missing`, once a usable certificate is in place for every certificate in its config ([ADR 0009](0009-stand-in-until-the-real-certificate.md), [STS-10](../standards/status-and-logs.md#systemd-and-exit-status)), so services can start after it. It does so before it runs any reload command, since a reload of a service ordered after it would otherwise wait for the client's own start.

The interval and the jitter are settings, with their defaults in the reference docs. The exit status of a run follows [STS-9](../standards/status-and-logs.md#systemd-and-exit-status).

### Consequences

- Good: one-shot runs make tests, cron jobs and scripts simple.
- Good: as a daemon, a new CSR or certificate is picked up quickly.
- Bad: two ways to run, both to test.
- Bad: on NFS or SMB shares, file watching doesn't see writes from other machines; there, the periodic run picks up a new CSR instead.

## Options compared

- Daemons only: harder to test and to run from cron.
- One run only: a new CSR waits for the next scheduled run, and systemd can't order services after a timer the way it can after a `Type=notify` service.
