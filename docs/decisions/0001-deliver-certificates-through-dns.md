---
status: accepted
date: 2026-12-10
decided-in: the initial design, before the RFC process (see the README); the CA certificates in DNS by https://github.com/RemkoMolier/certsync/issues/14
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

1. A CERT record with the leaf certificate, and the CA certificates above it in CERT records of their own, found through each certificate's Authority Key Identifier.
2. A CERT record with the leaf certificate only; the client fetches the intermediate from the certificate's CA Issuers URL.
3. CERT records with the whole chain, at the leaf's name.
4. TXT records holding the certificate in base64.
5. A TLSA record with the full certificate.

## Decision

Chosen: option 1. Every host already resolves names, so it needs no new service, account or credential to fetch its certificate.

Within DNS, option 1: each certificate sits in one CERT record ([RFC 4398](https://www.rfc-editor.org/rfc/rfc4398)), type PKIX, holding the leaf certificate in DER. CERT is the record type made for certificates, carries DER without encoding, and Knot and BIND both accept it through RFC 2136 updates. The CA certificates above the leaf, the root excepted, sit in CERT records of their own, named by their key identifier. Every certificate names its issuer's key in its Authority Key Identifier ([RFC 5280](https://www.rfc-editor.org/rfc/rfc5280#section-4.2.1.1)), so the client finds the next certificate up the chain without being told where to look, and fetches nothing over HTTP. A handful of these records serve every certificate in the zone. The root never comes from DNS: the client checks the chain against the roots the host already trusts. Where the records sit, and what they are called, are ADRs [0002](0002-single-issuer-zone.md) and [0003](0003-identify-each-csrs-certificate.md) and the [record names standard](../standards/record-names.md).

### Consequences

- Good: no new service, and no credential on any host.
- Good: a forged answer can withhold a certificate, but not get a bad one installed, since the client checks it against its own key and names, and its chain against the host's trusted roots ([security model](../explanation/security-model.md)).
- Good: the client sends nothing but DNS queries, so a forged certificate can't make it reach anywhere else ([SEC-7](../standards/security-review.md#what-certsync-may-write)). Hosts need no outbound HTTP, and a chain that needs a cross-signed root as well as the intermediate, as Let's Encrypt's [new hierarchy](https://letsencrypt.org/certificates/) does while its roots aren't widely trusted, needs nothing extra.
- Bad: many certificates don't fit a 1,232-byte UDP answer, so the client queries over TCP. Backlog spike 15 confirmed TCP works directly and through unbound.
- Bad: not every DNS provider's API handles CERT. Cloudflare's needs a change in its libdns module first.
- Bad: the issuer publishes, and later removes, the CA certificates as well. A missing one keeps a certificate from being installed, as an invalid one would.

## Options compared

- HTTP server or object store: a new service to run and secure, and hosts would need a way to reach and trust it.
- Push: the issuer would need a credential for every host, and something on each host would have to accept the connection.
- Shared folder: every host needs access to it, and the share becomes the thing to secure and keep available.
- Within DNS, the leaf only, with the intermediate fetched from its CA Issuers URL: a forged certificate can make the client send a request of the attacker's choosing, every host needs outbound HTTP, and one fetch isn't enough when the chain needs a cross-signed root too. Fetching only when DNS lacks a CA certificate keeps that risk for any forged answer.
- Within DNS, the whole chain at the leaf's name: every certificate carries copies of the same few CA certificates, and the name no longer holds exactly one CERT record, which keeps its answer unambiguous.
- Shipping the CA certificates with the package: Let's Encrypt adds and rotates intermediates, so an older package would stop working without warning.
- Within DNS, TXT records: base64 adds a third, records split into 255-byte strings, and the type says nothing about its content.
- Within DNS, a TLSA record: it means "this certificate is valid for this service" to DANE clients, and lives at `_port._proto.name`. Using it for delivery would mislead them.
