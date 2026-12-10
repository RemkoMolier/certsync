---
status: accepted
date: 2026-12-10
decided-in: https://github.com/RemkoMolier/certsync/issues/2
---

# 0009: Run once by default, and put a stand-in certificate in place on first start

## Context and problem

The issuer and the client can run from cron, from scripts and tests, or as daemons. And on a new host, a service that needs its certificate to start has none until the issuer publishes it. How do both programs run, and what does a new host do meanwhile?

## Decision drivers

- Easy to test and script.
- Services can always start.
- A real certificate is never replaced by anything worse.

## Options considered

1. Both run once and exit by default; `--daemon` keeps them running. The client installs a stand-in at once where nothing is installed and DNS has no valid certificate.
2. Both are daemons only.
3. The client waits for the real certificate, with a time-out.

## Decision

Chosen: option 1.

- **Issuer:** one run does the whole process and exits when every certificate that needed ordering or renewing is done. With `--daemon`, it watches the CSR folder and acts within a minute of a change, and also runs every 15 minutes, plus up to a minute at random. A lock keeps runs from overlapping.
- **Client:** one run installs each valid certificate from DNS that expires later than the live one, and exits. A certificate with nothing installed and no valid certificate in DNS gets a stand-in at once, for the same key and names, signed by a stand-in CA in the client's config directory; an invalid record counts as none, so a forged answer can't keep services from starting. The client makes that CA on its first run when it is missing and reuses it after that. With `--daemon`, the client tells systemd it is ready (`Type=notify`) after its first pass, then repeats every 15 minutes, plus up to a minute at random, swapping in the real certificate when it arrives.
- A stand-in never goes over a real certificate, its CA never enters the host's trust store, and any valid certificate from DNS replaces it.

### Consequences

- Good: services start on a new host, much as Debian's snakeoil certificate lets them.
- Good: one-shot runs make tests and cron jobs simple.
- Bad: until the real certificate arrives, mail apps and browsers warn. Mail servers that send without checking certificates still deliver, and DANE records of type 3 1 1 still match, since the stand-in uses the host's key. Senders that enforce MTA-STS, or DANE records pinning the CA (type 2), defer mail to the host until the real certificate is in place.

## Options compared

- Daemons only: harder to test and to run from cron.
- Waiting with a time-out: a service that starts after the client is held up, and the time-out is a guess.
