---
status: active
applies-to: ["internal/**", "cmd/**", "testdata/**", "contrib/dnscontrol/**"]
decided-in: docs/decisions/0003-identify-each-csrs-certificate.md; RN-11 from https://github.com/RemkoMolier/certsync/issues/8; RN-12 and RN-13 from https://github.com/RemkoMolier/certsync/issues/14
---

# Record names and the hash input

## Scope

How the issuer and the client both turn a CSR into the name of its certificate's record, where the CA certificates above it sit, and where Let's Encrypt checks each name. Both sides must get the same bytes, or the client never finds its certificate.

ZONE below is the issuer's zone, such as `_certsync.example.net`.

## Rules

### Names

- **RN-1.** A certificate's names MUST be the CSR's subject alternative names of type dNSName. A CSR with any other kind of subject alternative name, such as an IP address, email address or URI, or with a subject common name that is not among its DNS names, MUST be refused.
- **RN-2.** Each name MUST be in A-label form (punycode for internationalised names), lowercased, and without a trailing dot.
- **RN-3.** Duplicate names MUST be removed, and the rest sorted bytewise.

### The hash

- **RN-4.** HASH MUST be SHA-256 over the CSR's public key, as DER-encoded SubjectPublicKeyInfo, followed by the names from RN-3 joined by a newline (`\n`), with no newline at the end.
- **RN-5.** The record label MUST be the first 16 bytes of that hash, as 32 lowercase hexadecimal characters.
- **RN-6.** The certificate MUST be published as the only CERT record at `HASH.cert.ZONE`: type PKIX, key tag 0, algorithm 0, the certificate in DER, without the chain.

### Wildcards and challenges

- **RN-7.** The hash MUST keep a wildcard name as written, such as `*.example.org`.
- **RN-8.** A name's challenge MUST be answered at `NAME.challenge.ZONE`, where a wildcard uses its base name: `*.example.org` is answered at `example.org.challenge.ZONE`.

### The index

- **RN-9.** For each name of each published certificate, the issuer MUST keep one PTR record at `NAME.idx.ZONE` pointing to `HASH.cert.ZONE`. A wildcard's `*` label MUST be written `_wildcard` there.
- **RN-11.** For each published certificate, the issuer MUST keep one PTR record at `KEYHASH.key.ZONE` pointing to `HASH.cert.ZONE`. KEYHASH MUST be the first 16 bytes of SHA-256 over the certificate's public key, as DER-encoded SubjectPublicKeyInfo, as 32 lowercase hexadecimal characters.

### CA certificates

- **RN-12.** For each published certificate, the issuer MUST keep a CERT record at `KEYID.ca.ZONE` for every CA certificate above the leaf in the chain Let's Encrypt returned with it, the root excepted: type PKIX, key tag 0, algorithm 0, the certificate in DER. KEYID MUST be that CA certificate's Subject Key Identifier, in lowercase hexadecimal. A name MAY hold more than one CERT record, since several CA certificates can share a key, as a cross-signed one does. The issuer MUST remove a record once no published certificate's chain includes it, and MUST report, not publish, a certificate whose chain lacks these identifiers.
- **RN-13.** The client MUST look up the CA certificate above each certificate at the name formed from that certificate's Authority Key Identifier, in lowercase hexadecimal, under `ca.ZONE`.

### Limits

- **RN-10.** A name whose challenge or index name would be longer than 253 characters MUST be refused with a clear message.

## Rationale

Hashing the key with the names gives each host's certificate a name of its own, even when two hosts ask for the same names with different keys, and lets the client find its record without asking anyone. Lowercasing, A-labels and sorting make the input exact. Using only the first 16 bytes keeps the label short; collisions at 128 bits are not a practical concern here.

A certificate's Authority Key Identifier is the one thing it says about the certificate that signed it, so naming CA certificates by their key identifier lets the client walk up the chain without being told where to look.

## Examples

For a CSR for `www.example.org`, `Example.org` and `example.org`, the hash input is the public key followed by these names:

```text
example.org
www.example.org
```

## Checks

Test vectors in `testdata/` feed the tests of both the issuer and the client, so neither can drift. They arrive with the first code that computes the hash.

## References

- [ADR 0001: deliver certificates to clients through DNS](../decisions/0001-deliver-certificates-through-dns.md)
- [ADR 0003: identify each CSR's certificate uniquely](../decisions/0003-identify-each-csrs-certificate.md)
- [ADR 0004: look up certificates by key, by certificate and by domain name](../decisions/0004-look-up-by-key-certificate-and-name.md)
- [RFC #8](https://github.com/RemkoMolier/certsync/issues/8), which added RN-11, and [RFC #14](https://github.com/RemkoMolier/certsync/issues/14), which added RN-12 and RN-13.
- [RFC 4398](https://www.rfc-editor.org/rfc/rfc4398), the CERT record.
- [RFC 5280, section 4.2.1.1](https://www.rfc-editor.org/rfc/rfc5280#section-4.2.1.1), the Authority Key Identifier.
- [RFC 7929](https://www.rfc-editor.org/rfc/rfc7929), OPENPGPKEY: prior art for naming a record by a hash.
