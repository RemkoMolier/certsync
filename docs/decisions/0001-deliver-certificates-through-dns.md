---
status: accepted
date: 2026-12-10
decided-in: the initial design, before the RFC process (see the README)
---

# 0001: Deliver certificates to clients through DNS

## Context and problem

Edge hosts need their certificates, but should hold no credentials, and nothing may connect to them or to the issuer ([SEC-17](../standards/security-review.md#network)). How do certificates get from the issuer to the hosts?

## Decision drivers

- No credentials on the hosts.
- Nothing listens, anywhere.
- It uses what every host already has.
- The client can check what it receives before installing it.

## Options considered

1. DNS: the issuer publishes each certificate in a zone, and the client looks it up through its ordinary resolver.
2. An HTTP server or object store that the client downloads from.
3. A push to each host, over SSH or through configuration management.
4. A shared folder that every host mounts.

Within DNS, for how a certificate sits there:

1. A CERT record with the leaf certificate only; the client fetches the intermediate from the certificate's CA Issuers URL.
2. CERT records with the whole chain.
3. TXT records holding the certificate in base64.
4. A TLSA record with the full certificate.

## Decision

Chosen: option 1. Every host already resolves names, so it needs no new service, account or credential to fetch its certificate.

Within DNS, option 1: each certificate sits in one CERT record ([RFC 4398](https://www.rfc-editor.org/rfc/rfc4398)), type PKIX, holding the leaf certificate in DER. CERT is the record type made for certificates, carries DER without encoding, and Knot and BIND both accept it through RFC 2136 updates. The leaf alone keeps answers small; the client fetches the intermediate from the certificate's CA Issuers URL. Where the record sits, and what it is called, are ADRs [0002](0002-single-issuer-zone.md) and [0003](0003-identify-each-csrs-certificate.md).

### Consequences

- Good: no new service, and no credential on any host.
- Good: a forged answer can withhold a certificate, but not get a bad one installed, since the client checks it against its own key and names ([security model](../explanation/security-model.md)).
- Bad: many certificates don't fit a 1,232-byte UDP answer, so the client queries over TCP. Backlog spike 15 confirmed TCP works directly and through unbound.
- Bad: not every DNS provider's API handles CERT. Cloudflare's needs a change in its libdns module first.
- Bad: because the intermediate is fetched, a forged certificate can make the client send one bounded request per run ([SEC-7](../standards/security-review.md#what-certsync-may-write)). Publishing the intermediate in DNS too would remove that, and is a candidate for an RFC.

## Options compared

- HTTP server or object store: a new service to run and secure, and hosts would need a way to reach and trust it.
- Push: the issuer would need a credential for every host, and something on each host would have to accept the connection.
- Shared folder: every host needs access to it, and the share becomes the thing to secure and keep available.
- Within DNS, the whole chain: larger answers for every certificate, for intermediates that change rarely; worth reconsidering for the intermediate alone, as above.
- Within DNS, TXT records: base64 adds a third, records split into 255-byte strings, and the type says nothing about its content.
- Within DNS, a TLSA record: it means "this certificate is valid for this service" to DANE clients, and lives at `_port._proto.name`. Using it for delivery would mislead them.
