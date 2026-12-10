---
status: accepted
date: 2026-12-10
decided-in: the design review of 10 December 2026
---

# 0004: Keep a PTR index of certificates by name

## Context and problem

Records named by a hash ([ADR 0003](0003-records-named-by-a-hash.md)) tell a person nothing. To see which certificates exist for `mail.example.org`, someone would have to know every key. How can people and monitoring list them?

## Decision drivers

- One query answers "which certificates hold this name?".
- It uses plain DNS, with no other service.
- Clients don't depend on it.

## Options considered

1. PTR records at `NAME.idx.ZONE`, one for each certificate holding NAME, each pointing to its `HASH.cert.ZONE`.
2. A TXT record at `NAME.idx.ZONE` listing the hashes.
3. A CNAME at `NAME.idx.ZONE`.
4. No index.

## Decision

Chosen: option 1, as DNS-SD ([RFC 6763](https://www.rfc-editor.org/rfc/rfc6763)) lists service instances with PTR records. A wildcard's `*` label is written `_wildcard` in the index, since a `*` in an owner name is a DNS wildcard.

### Consequences

- Good: `dig PTR mail.example.org.idx.ZONE` lists every certificate for the name; spike 15 confirmed it through unbound.
- Good: adding or removing one certificate changes one record, not a shared list.
- Bad: more records for the issuer to keep in step; each run's reconcile step removes those whose certificate is gone.

## Options compared

- TXT list: one record that every change rewrites, with no type saying what it holds.
- CNAME: a name may hold only one CNAME, so it can't list two certificates.
- No index: fine for clients, but leaves people and monitoring blind.

## More information

- [Record names standard](../standards/record-names.md), RN-9.
