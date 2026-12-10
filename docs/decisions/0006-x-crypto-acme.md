---
status: accepted
date: 2026-12-10
decided-in: the design review of 10 December 2026
---

# 0006: Use golang.org/x/crypto/acme rather than lego

## Context and problem

The issuer needs an ACME client to order, renew and revoke certificates. Which library should it use?

## Decision drivers

- certsync writes its own DNS records: challenge TXT values, but also CERT and PTR, through one libdns destination.
- Few dependencies, with permissive licences.
- Control over each step: placing a challenge, waiting for every authoritative server, then asking for validation.

## Options considered

1. [golang.org/x/crypto/acme](https://pkg.go.dev/golang.org/x/crypto/acme), a low-level ACME client.
2. [lego](https://github.com/go-acme/lego), a full ACME client with its own DNS providers.

## Decision

Chosen: option 1. lego's DNS providers only place and remove challenge TXT records, through environment variables per provider. certsync would still need its own DNS code for CERT and PTR, so lego's providers would add a second way to reach DNS, not replace it.

### Consequences

- Good: one way to reach DNS, and a small, BSD-licensed dependency.
- Bad: certsync writes the order flow itself: authorisations, challenges, waiting, finalising, and renewal with ARI. Task 24 designs it, and checks what the library offers for ARI.

## Options compared

- lego: mature and broad, but its strength, many DNS providers for challenges, is the part certsync does differently.

## More information

- [ADR 0005](0005-one-libdns-destination.md)
