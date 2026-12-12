---
status: accepted
date: 2026-12-10
decided-in: the initial design, before the RFC process (see the README); the key index by https://github.com/RemkoMolier/certsync/issues/8
---

# 0004: Look up certificates by key, by certificate and by domain name

## Context and problem

A certificate's identity is its hash ([ADR 0003](0003-identify-each-csrs-certificate.md)), which the client works out from its key and names. People and monitoring, though, ask other questions: which certificates exist for `mail.example.org`, or which certificates one host key holds, for example before that key is revoked. Without knowing every key and set of names, they can't find them. How can certificates be looked up each of these ways?

## Decision drivers

- One query answers each question.
- It uses plain DNS, with no other service.
- Clients don't depend on the extra lookups.

## Options considered

For the lookups by key and by domain name, next to the lookup by certificate at `HASH.cert.ZONE`:

1. PTR records, one for each certificate that holds the key or the name, each pointing to its `HASH.cert.ZONE`.
2. A TXT record listing the hashes.
3. A CNAME.
4. No extra lookups.

## Decision

Chosen: option 1, as DNS-SD ([RFC 6763](https://www.rfc-editor.org/rfc/rfc6763)) lists service instances with PTR records.

- **By certificate:** `HASH.cert.ZONE` holds the certificate's one CERT record. This is what the client uses.
- **By key:** `KEYHASH.key.ZONE` holds one PTR record for each certificate with that key. KEYHASH is the first half of a SHA-256 hash of the public key, so the certificates a revocation will affect are one query away until the issuer removes them.
- **By domain name:** `NAME.idx.ZONE` holds one PTR record for each certificate with that name. A wildcard's `*` label is written `_wildcard` there, since a `*` in an owner name is a DNS wildcard.

The [record names standard](../standards/record-names.md) has the exact names.

### Consequences

- Good: `dig PTR mail.example.org.idx.ZONE` lists every certificate for the name, and `dig PTR KEYHASH.key.ZONE` every certificate for a key; backlog spike 15 found, in the lab, that PTR lists work through unbound, which stays provisional until the spike is finished and published ([ADR 0001](0001-deliver-certificates-through-dns.md)).
- Good: adding or removing one certificate changes a few records, not a shared list.
- Bad: more records for the issuer to keep in step; each run's reconcile step removes those whose certificate is gone.

## Options compared

- TXT list: one record that every change rewrites, with no type saying what it holds.
- CNAME: a name may hold only one CNAME, so it can't list two certificates.
- No extra lookups: fine for clients, but leaves people and monitoring blind.
