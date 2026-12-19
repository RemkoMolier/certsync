---
status: active
applies-to: ["internal/**", "cmd/**", "testdata/**", "contrib/dnscontrol/**"]
decided-in: docs/decisions/0003-identify-each-csrs-certificate.md; RN-11 from https://github.com/RemkoMolier/certsync/issues/8; RN-12 to RN-15 from https://github.com/RemkoMolier/certsync/issues/14; RN-1's host names, RN-12's tie-break, and RN-13's chain walk and its repair from the issuance record, from the maintainer's review of https://github.com/RemkoMolier/certsync/pull/12; RN-1's bare `*` from the maintainer's decision on https://github.com/RemkoMolier/certsync/issues/51
---

# Record names and the hash input

## Scope

How the issuer and the client both turn a CSR into the name of its certificate's record, where the CA certificates above it sit, and where Let's Encrypt checks each name. Both sides must get the same bytes, or the client never finds its certificate.

ZONE below is the issuer's zone, such as `_certsync.example.net`.

## Rules

### Names

- **RN-1.** A certificate's names MUST be the CSR's subject alternative names of type dNSName. A CSR with any other kind of subject alternative name, such as an IP address, email address or URI, or with a subject common name that is not among its DNS names, MUST be refused, as MUST one without any DNS name, or with a name that isn't a valid host name: labels of 1 to 63 letters, digits and hyphens, none starting or ending with a hyphen, apart from a `*` that is the whole first label of a name with at least one more label.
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

- **RN-12.** For each published certificate, the issuer MUST keep a CERT record at `KEYID.ca.ZONE` for every CA certificate above the leaf in its chain, as Let's Encrypt returned it, except a self-signed one: type PKIX, key tag 0, algorithm 0, the certificate in DER. Cross-signed CA certificates MUST be published. KEYID MUST be the octets of the keyIdentifier field in that CA certificate's Subject Key Identifier extension, in lowercase hexadecimal. A name MUST hold exactly one CERT record. Several CA certificates can share a key, as a cross-signed one does; of those, the name holds the one issued latest, by its notBefore time, then the one that expires latest, then the one whose DER sorts first bytewise, which the issuer can tell from the zone alone.
- **RN-13.** The issuer MUST write a certificate's records from the root down to the leaf: the CA record nearest the root first, each one below it next, and the leaf's CERT record and its PTR records last. On the authoritative servers, every name a client follows then already holds its record, and a failure part-way never leaves the leaf being written without its chain. It MUST remove records in the opposite order, from the leaf up. To replace a CA record with the one RN-12 prefers for the same key, it MUST remove the old record and add the new one in one atomic update, as an RFC 2136 update is, so the authoritative servers never show the name empty or with two records. Where the DNS provider can't, it MUST add the new record before removing the old one; a client that meets the overlap refuses it and installs nothing from DNS. It MUST remove a CA record once that CA certificate has expired, and MUST NOT remove it before then, except to replace it as above, even when no published certificate's chain, followed as in RN-15, reaches its name any more. A cached record therefore never points at a name emptied while its certificate was still valid, and the issuer needs no state beyond the zone to time the removal. Resolvers make the zone only eventually consistent. For up to a record's TTL, a client can meet an older CA record, and keeps the chain it leads to until its next certificate, or until that chain stops verifying. For up to the zone's negative-caching TTL ([RFC 2308](https://www.rfc-editor.org/rfc/rfc2308)), it can meet a cached "no such name". It then installs a chain cut short if that still verifies, and repairs it on a later run ([SEC-6](security-review.md#what-certsync-may-write)); otherwise it installs nothing from DNS that run. Because CA records are shared, a failure while replacing one can still break the chain of a leaf published earlier. So each run, after removing expired CA records, the issuer MUST walk every published certificate's chain as a client does (RN-15), but asking the authoritative servers, so a cached answer can't mislead it; a lookup that gets no authoritative answer is reported, and that walk skipped. Where a name holds more than one record, it MUST finish the replacement, keeping the one RN-12 calls for. Where a chain doesn't verify against a root in the issuer's trust store, or the newest certificate in the issuance record for a CSR still in the folder isn't published, the issuer MUST publish it again from its issuance record ([ADR 0005](../decisions/0005-csr-folder-as-database.md)), CA records included as RN-12 picks them, and report it if that chain doesn't verify either. Two exceptions come first, and the issuer reports them instead: a certificate whose key is on the revocation list MUST NOT be published or published again, since revocation takes precedence over every publication; and a certificate MUST NOT be published over a published one for the same CSR that was issued later, by its notBefore time, as a record restored from an old backup could try. A repair never orders a certificate.
- **RN-14.** The issuer MUST skip and report a CSR, as for a failed check, when the chain it received has a CA certificate without a Subject Key Identifier, a certificate whose Authority Key Identifier doesn't hold the next certificate's Subject Key Identifier, a key identifier that is empty or longer than 31 bytes, or a `KEYID.ca.ZONE` name longer than 253 characters. Let's Encrypt's chains have none of these.
- **RN-15.** The client MUST look up the CA certificate above each certificate at `KEYID.ca.ZONE`, where KEYID is the octets of the keyIdentifier field in that certificate's Authority Key Identifier extension, in lowercase hexadecimal. The one record there MUST be a CA certificate whose subject equals that certificate's issuer, whose public key verifies its signature, that is valid now and that is not self-signed; any other answer is refused. The client follows the chain up this way until a name holds no record, or a certificate has no usable keyIdentifier (none, empty or longer than 31 bytes), through at most four CA certificates ([SEC-6](security-review.md#what-certsync-may-write)), and installs the leaf with every CA certificate it followed, in order. A lookup that fails, or an answer refused under SEC-6 or here, installs no certificate from DNS and counts as no valid certificate ([SEC-8](security-review.md#what-certsync-may-write)); a failure never ends the walk early.

### Limits

- **RN-10.** A name whose challenge or index name would be longer than 253 characters MUST be refused with a clear message.

## Rationale

Hashing the key with the names gives each host's certificate a name of its own, even when two hosts ask for the same names with different keys, and lets the client find its record without asking anyone. Lowercasing, A-labels and sorting make the input exact. Using only the first 16 bytes keeps the label short; collisions at 128 bits are not a practical concern here.

A certificate's Authority Key Identifier is the one thing it says about the certificate that signed it, so naming CA certificates by their key identifier lets the client walk up the chain without being told where to look. A key identifier of at most 31 bytes fits one 63-character label; Let's Encrypt's are 20.

## Examples

For a CSR for `www.example.org`, `Example.org` and `example.org`, the hash input is the public key followed by these names:

```text
example.org
www.example.org
```

## Checks

Test vectors in `testdata/` are to feed the tests of both the issuer and the client, so neither can drift. Those for the names and the hash are in `testdata/recordname/`, made by `scripts/make-recordname-vectors.sh`: each CSR's names or kind of refusal, HASH, KEYHASH, and challenge and index names, each marked where RN-10 refuses it. Until the issuer and the client exist, they feed the tests of `internal/recordname`, the package both will use. Vectors for the `ca` names of a real Let's Encrypt chain will arrive with the first code that computes them.

## References

- [ADR 0001: deliver certificates to clients through DNS](../decisions/0001-deliver-certificates-through-dns.md)
- [ADR 0003: identify each CSR's certificate uniquely](../decisions/0003-identify-each-csrs-certificate.md)
- [ADR 0004: look up certificates by key, by certificate and by domain name](../decisions/0004-look-up-by-key-certificate-and-name.md)
- [RFC #8](https://github.com/RemkoMolier/certsync/issues/8), which added RN-11, [RFC #14](https://github.com/RemkoMolier/certsync/issues/14), which added RN-12 to RN-15, the maintainer's review of [#12](https://github.com/RemkoMolier/certsync/pull/12), for RN-1's host names, RN-12's tie-break, and RN-13's chain walk and its repair from the issuance record, and the maintainer's decision on [#51](https://github.com/RemkoMolier/certsync/issues/51), for RN-1's bare `*`.
- [RFC 4398](https://www.rfc-editor.org/rfc/rfc4398), the CERT record.
- [RFC 5280, section 4.2.1.1](https://www.rfc-editor.org/rfc/rfc5280#section-4.2.1.1), the Authority Key Identifier.
- [RFC 7929](https://www.rfc-editor.org/rfc/rfc7929), OPENPGPKEY: prior art for naming a record by a hash.
