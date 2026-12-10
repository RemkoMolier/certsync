---
status: accepted
date: 2026-12-10
decided-in: the design review of 10 December 2026
---

# 0001: Publish certificates as CERT records in DNS

## Context and problem

Edge hosts need their certificates, but should hold no credentials and accept no connections from the issuer. DNS already reaches every host, through the resolver it has. In which form should a certificate sit in DNS?

## Decision drivers

- A host fetches its certificate with an ordinary lookup.
- The record type is meant for certificates, so tools and people read it right.
- No encoding overhead, since certificates are large for DNS.

## Options considered

1. A CERT record ([RFC 4398](https://www.rfc-editor.org/rfc/rfc4398)), type PKIX, holding the certificate in DER.
2. TXT records holding the certificate in base64.
3. A TLSA record with the full certificate.
4. An HTTP server or object store, outside DNS.

## Decision

Chosen: option 1. CERT is the record type made for storing certificates, carries DER without encoding, and Knot and BIND both accept it through RFC 2136 updates. The record holds the leaf certificate only; the client fetches the intermediate from its CA Issuers URL.

### Consequences

- Good: no new service, and no credential on any host.
- Bad: many certificates don't fit a 1,232-byte UDP answer, so the client queries over TCP. Spike 15 confirmed TCP works directly and through unbound.
- Bad: not every DNS provider's API handles CERT. Cloudflare's needs a change in its libdns module first.

## Options compared

- TXT: works everywhere, but base64 adds a third, records split into 255-byte strings, and the type says nothing about its content.
- TLSA: means "this certificate is valid for this service" to DANE clients, and lives at `_port._proto.name`. Using it for distribution would mislead them.
- HTTP or object store: a new service to run and secure, and hosts would need a way to reach and trust it.

## More information

- [Architecture](../explanation/architecture.md)
- [ADR 0003](0003-records-named-by-a-hash.md), for where the record sits.
