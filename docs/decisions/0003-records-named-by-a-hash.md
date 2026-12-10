---
status: accepted
date: 2026-12-10
decided-in: RFC 11 in the first backlog
---

# 0003: Name each certificate's record by a hash of its key and names

## Context and problem

Each certificate needs a name in ZONE that both the issuer and the client can work out alone. Two hosts may ask for the same names with different keys, and one key may be used for several certificates with different names. What should the record be called?

## Decision drivers

- Issuer and client compute the same name, byte for byte, without talking.
- Every key and set of names gets a record of its own.
- The name fits DNS's limits.

## Options considered

1. A hash of the CSR's public key and its normalised names.
2. The certificate's first name, or the host's name.
3. A hash of the CSR file's bytes.

## Decision

Chosen: option 1. HASH is SHA-256 over the DER-encoded public key followed by the names, lowercased, in A-label form, deduplicated, sorted and joined by newlines; its first 16 bytes, in hex, make the label of `HASH.cert.ZONE`. The [record names standard](../standards/record-names.md) has the exact rules.

### Consequences

- Good: the client needs only its key and its config to find its record.
- Good: two hosts with the same names get separate certificates and records.
- Bad: a person can't read which certificate a record holds from its name. The PTR index ([ADR 0004](0004-ptr-index-by-name.md)) covers that.
- Bad: both sides must follow the normalisation exactly, so shared test vectors are required.

## Options compared

- By name: two hosts with the same names but different keys would overwrite each other.
- By the CSR's bytes: an ECDSA signature differs every time, so a new CSR for the same key and names would get a new record.

## More information

- [RFC 7929](https://www.rfc-editor.org/rfc/rfc7929), OPENPGPKEY, names records by a hash in the same way.
