---
status: accepted
date: 2026-12-12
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

For how a certificate and the CA certificates above it reach the client:

1. A CERT record with the leaf certificate, and the CA certificates above it in CERT records of their own, found through each certificate's Authority Key Identifier.
2. A CERT record with the leaf certificate only; the client fetches the intermediate from the certificate's CA Issuers URL.
3. As option 2, but fetching only when DNS lacks a CA certificate.
4. CERT records with the whole chain, at the leaf's name.
5. TXT records holding the certificate in base64.
6. A TLSA record with the full certificate.
7. The leaf from DNS, with the CA certificates shipped in certsync's package.

## Decision

Chosen: option 1. Every host already resolves names, so it needs no new service, account or credential to fetch its certificate.

For the records, option 1: each certificate sits in one CERT record ([RFC 4398](https://www.rfc-editor.org/rfc/rfc4398)), type PKIX, holding the leaf certificate in DER. CERT is the record type made for certificates, carries DER without encoding, and Knot and BIND both accept it through RFC 2136 updates.

The CA certificates above the leaf sit in CERT records of their own, named by their key identifier: every one in the chain Let's Encrypt returns, except a self-signed root, so cross-signed ones are published too. Every certificate names its issuer's key in its Authority Key Identifier ([RFC 5280](https://www.rfc-editor.org/rfc/rfc5280#section-4.2.1.1)), so the client follows those names up the chain without being told where to look, up to four CA certificates, and fetches nothing over HTTP. Each key identifier holds one record: of the CA certificates with that key, the one issued latest, so a handful of records serve every certificate in the zone and the client never has to choose.

The client installs the leaf with every CA certificate it followed, in order, so each host serves the whole chain from the zone, whatever its own trust store holds. It accepts that chain only if it verifies against the roots the host already trusts; a root never comes from DNS. Where the records sit, and what they are called, are ADRs [0002](0002-single-issuer-zone.md) and [0003](0003-identify-each-csrs-certificate.md) and the [record names standard](../standards/record-names.md).

### Consequences

- Good: no new service, and no credential on any host.
- Good: a forged answer can withhold a certificate, but not get a bad one installed, since the client checks it against its own key and names, and its chain against the host's trusted roots ([security model](../explanation/security-model.md)).
- Good: the client makes no network request but DNS queries, so a forged certificate can't make it reach anywhere else ([SEC-7](../standards/security-review.md#what-certsync-may-write)). Hosts need no outbound HTTP.
- Good: long chains need nothing extra. Let's Encrypt's [default ECDSA chain](https://letsencrypt.org/certificates/) already has three CA certificates above the leaf: the intermediate, Root YE cross-signed by ISRG Root X2, and ISRG Root X2 cross-signed by ISRG Root X1. Four leaves room for one more.
- Bad: many certificates don't fit a 1,232-byte UDP answer, so the client queries over TCP. [Spike #17](https://github.com/RemkoMolier/certsync/issues/17) found, with Knot, BIND and unbound in a lab, that TCP works directly and through unbound, and that a chain of several CA certificates with a cross-sign, an atomic replacement and resolver caches behave as RN-12 to RN-15 say. It didn't cover the client through systemd-resolved, a provider's API, real Let's Encrypt chains or DNSSEC, which stay to be checked.
- Bad: not every DNS provider's API handles CERT. Cloudflare's takes CERT records in a structured form that the code the issuer uses for it has to support first.
- Bad: the issuer publishes, and later removes, the CA certificates as well. A missing one keeps a certificate from being installed, unless the host's trust store covers the gap.
- Bad: when Let's Encrypt replaces a cross-sign, a host keeps serving the one it installed until its next certificate, or until that chain stops verifying, since the client replaces a certificate only with one issued later, or with the same one on a chain that verifies where the installed one doesn't, or on a longer one ([SEC-6](../standards/security-review.md#what-certsync-may-write)).
- Bad: through resolver caches the zone is only eventually consistent. For up to a record's TTL, a client can meet an older CA record, and keeps the chain it leads to until its next certificate, or until that chain stops verifying. For up to the zone's negative-caching TTL, it can meet a cached "no such name", and then installs a chain cut short if that still verifies, repairing it on a later run, or otherwise nothing from DNS that run. So that no cached record points at an emptied name, the issuer removes a CA record only once its certificate has expired, even when no chain reaches it any more. The zone keeps a few unused public CA certificates, and the issuer needs no state beyond the zone to time that removal ([RN-13](../standards/record-names.md#ca-certificates)).
- Bad: an attacker who controls the host's DNS answers can withhold the top of the chain. If the host still verifies the shorter chain, it installs and serves it, and peers that need the missing cross-sign can't verify the host. That is withholding, like the rest of what a forged answer can do.

## Options compared

- HTTP server or object store: a new service to run and secure, and hosts would need a way to reach and trust it.
- Push: the issuer would need a credential for every host, and something on each host would have to accept the connection.
- Shared folder: every host needs access to it, and the share becomes the thing to secure and keep available.
- The leaf only, with the intermediate fetched from its CA Issuers URL: a forged certificate can make the client send a request of the attacker's choosing, every host needs outbound HTTP, and one fetch isn't enough when the chain holds cross-signs too. Ruling out private addresses would narrow the risk, not remove it.
- Fetching only when DNS lacks a CA certificate: keeps that risk for any forged answer.
- The whole chain at the leaf's name: every certificate carries copies of the same few CA certificates, and the name no longer holds exactly one CERT record, which keeps its answer unambiguous.
- TXT records: base64 adds a third, records split into 255-byte strings, and the type says nothing about its content.
- A TLSA record: it means "this certificate is valid for this service" to DANE clients, and lives at `_port._proto.name`. Using it for delivery would mislead them.
- CA certificates shipped in the package: Let's Encrypt adds and rotates intermediates, so an older package would stop working without warning.
