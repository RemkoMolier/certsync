---
status: accepted
date: 2026-12-10
decided-in: the design review of 10 December 2026
---

# 0002: Delegate each challenge by CNAME to the issuer's zone

## Context and problem

The DNS-01 challenge needs a TXT record at `_acme-challenge.NAME`, in each domain's own zone. The domains sit at several DNS providers, each with its own account and credentials. How does the issuer answer challenges without holding all of them?

## Decision drivers

- The issuer holds as few credentials as possible, each as narrow as possible.
- Adding a name stays an ordinary DNS change.
- It works with any DNS provider.

## Options considered

1. A CNAME from `_acme-challenge.NAME` to `NAME.challenge.ZONE`, where ZONE is a zone only the issuer writes to.
2. The issuer holds a credential for every provider, and writes each challenge in the domain's own zone, as DNSControl's old `get-certs` did.
3. HTTP-01 on each edge host.

## Decision

Chosen: option 1. Let's Encrypt follows the CNAME when it checks a challenge, as [Let's Encrypt](https://letsencrypt.org/docs/challenge-types/) and the [EFF](https://www.eff.org/deeplinks/2018/02/technical-deep-dive-securing-automation-acme-dns-challenge-validation) describe. The issuer then needs one key, for one zone, limited by the DNS server to TXT, CERT and PTR updates plus zone transfers.

### Consequences

- Good: one narrow credential, and no domain provider's credential on the issuer.
- Good: a name without the CNAME can't be ordered, so the CNAME is also the gate (see [ADR 0013](0013-challenge-cnames-outside-certsync.md)).
- Bad: anyone can see which domains point into ZONE. Nothing in it is secret.
- Bad: a wildcard and its base name share one challenge name, `example.org.challenge.ZONE`, so the issuer must add and remove only its own TXT values.

## Options compared

- Credentials per provider: many powerful credentials in one place, `IGNORE` rules in every domain, and DNSControl would need to read CERT records, which it documents no support for.
- HTTP-01: needs each name to reach a host on port 80, rules out wildcards, and puts an ACME client on every host.

## More information

- [acme-dns](https://github.com/joohoi/acme-dns) is prior art for a zone that only answers challenges.
- [Security model](../explanation/security-model.md)
