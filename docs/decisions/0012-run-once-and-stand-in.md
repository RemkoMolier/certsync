---
status: accepted
date: 2026-12-10
decided-in: the design review of 10 December 2026
---

# 0012: Run once by default, and put a stand-in certificate in place on first start

## Context and problem

The issuer and the client can run from cron, from scripts and tests, or as daemons. And on a new host, a service that needs its certificate to start has none until the issuer publishes it. How do both programs run, and what does a new host do meanwhile?

## Decision drivers

- Easy to test and script.
- Services can always start.
- A real certificate is never replaced by anything worse.

## Options considered

1. Both run once and exit by default; `--daemon` keeps them running. The client installs a stand-in at once where nothing is installed and nothing is in DNS.
2. Both are daemons only.
3. The client waits for the real certificate, with a time-out.

## Decision

Chosen: option 1.

- **Issuer:** one run does the whole process and exits when every certificate that needed ordering or renewing is done. With `--daemon`, it watches the CSR folder and acts within a minute of a change, and also runs every 15 minutes, plus up to a minute at random. A lock keeps runs from overlapping.
- **Client:** one run installs each real certificate that DNS has and is newer, and exits. A certificate with nothing installed and nothing in DNS gets a stand-in at once, for the same key and names, signed by a stand-in CA in the client's config directory. The client makes that CA on its first run when it is missing and reuses it after that. With `--daemon`, the client tells systemd it is ready (`Type=notify`) after its first pass, then repeats every 15 minutes, plus up to a minute at random, swapping in the real certificate when it arrives.
- A stand-in never goes over a real certificate.

### Consequences

- Good: services start on a new host, much as Debian's snakeoil certificate lets them.
- Good: one-shot runs make tests and cron jobs simple.
- Bad: until the real certificate arrives, mail apps and browsers warn, and DANE or MTA-STS checks fail. Mail between servers still flows.

## Options compared

- Daemons only: harder to test and to run from cron.
- Waiting with a time-out: a service that starts after the client is held up, and the time-out is a guess.
