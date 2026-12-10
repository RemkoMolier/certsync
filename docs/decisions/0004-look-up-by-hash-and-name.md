---
status: accepted
date: 2026-12-10
decided-in: the initial design, before the RFC process (see the README)
---

# 0004: Look up certificates by hash and by domain name

## Context and problem

A certificate's identity is its hash ([ADR 0003](0003-identify-each-csrs-certificate.md)), which the client works out from its key and names. People and monitoring, though, think in domain names: to see which certificates exist for `mail.example.org`, they would have to know every key. How can certificates be looked up both ways?

## Decision drivers

- One query answers "which certificates hold this name?".
- It uses plain DNS, with no other service.
- Clients don't depend on the name lookup.

## Options considered

For the lookup by name, next to the lookup by hash at `HASH.cert.ZONE`:

1. PTR records at `NAME.idx.ZONE`, one for each certificate holding NAME, each pointing to its `HASH.cert.ZONE`.
2. A TXT record at `NAME.idx.ZONE` listing the hashes.
3. A CNAME at `NAME.idx.ZONE`.
4. No lookup by name.

## Decision

Chosen: option 1, as DNS-SD ([RFC 6763](https://www.rfc-editor.org/rfc/rfc6763)) lists service instances with PTR records.

- **By hash:** `HASH.cert.ZONE` holds the certificate's one CERT record. This is what the client uses.
- **By domain name:** `NAME.idx.ZONE` holds one PTR record for each certificate with that name. A wildcard's `*` label is written `_wildcard` there, since a `*` in an owner name is a DNS wildcard.

### Consequences

- Good: `dig PTR mail.example.org.idx.ZONE` lists every certificate for the name; backlog spike 15 confirmed it through unbound.
- Good: adding or removing one certificate changes one record, not a shared list.
- Bad: more records for the issuer to keep in step; each run's reconcile step removes those whose certificate is gone.

## Options compared

- TXT list: one record that every change rewrites, with no type saying what it holds.
- CNAME: a name may hold only one CNAME, so it can't list two certificates.
- No lookup by name: fine for clients, but leaves people and monitoring blind.

## More information

- [Record names standard](../standards/record-names.md), RN-9.
