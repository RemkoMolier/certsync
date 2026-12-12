---
status: accepted
date: 2026-12-10
decided-in: RFC 11 in the first backlog
---

# 0003: Identify each CSR's certificate uniquely

## Context and problem

The issuer and the client must agree on which certificate belongs to which CSR, and where it sits in ZONE, without talking to each other. Two hosts may ask for the same names with different keys, and one key may be used for several certificates with different names. How is a CSR's certificate identified?

## Decision drivers

- Issuer and client derive the same identity, byte for byte, from the CSR alone.
- Every key and set of names gets an identity of its own.
- The identity fits in a DNS label.

## Options considered

1. A hash of the CSR's public key and its normalised names.
2. The certificate's first name, or the host's name.
3. A hash of the CSR file's bytes.

## Decision

Chosen: option 1. HASH is SHA-256 over the DER-encoded public key followed by the names, lowercased, in A-label form, deduplicated, sorted and joined by newlines; its first 16 bytes, in hex, are the certificate's identity, and its record sits at `HASH.cert.ZONE`. The [record names standard](../standards/record-names.md) has the exact rules.

### Consequences

- Good: the client needs only its key and its config to find its certificate.
- Good: two hosts with the same names get separate certificates and records.
- Bad: a person can't read which certificate a record holds from its name. [ADR 0004](0004-look-up-by-key-certificate-and-name.md) adds lookups by key and by name.
- Bad: both sides must follow the normalisation exactly, so shared test vectors are required.

## Options compared

- By name: two hosts with the same names but different keys would overwrite each other.
- By the CSR's bytes: an ECDSA signature differs every time, so a new CSR for the same key and names would get a new identity.

## More information

- [RFC 7929](https://www.rfc-editor.org/rfc/rfc7929), OPENPGPKEY, names records by a hash in the same way.
