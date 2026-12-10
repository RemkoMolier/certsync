---
status: accepted
date: 2026-12-10
decided-in: the design review of 10 December 2026
---

# 0005: Write to exactly one DNS destination, through libdns

## Context and problem

The issuer writes TXT, CERT and PTR records into ZONE. ZONE may be served by a server of your own, such as Knot or BIND, or by a provider with an API. How does the issuer write to it?

## Decision drivers

- One credential, for one zone ([ADR 0002](0002-challenges-delegated-by-cname.md)).
- Support for RFC 2136 and for provider APIs, without writing each one.
- A permissive licence.

## Options considered

1. One destination per issuer, reached through a [libdns](https://github.com/libdns/libdns) module, with RFC 2136 first.
2. Several destinations, chosen per zone.
3. RFC 2136 only, with certsync's own code on [miekg/dns](https://github.com/miekg/dns).

## Decision

Chosen: option 1. libdns modules share one interface, so a provider can be added later without changing the issuer. ZONE is a single zone, so it needs a single destination.

### Consequences

- Good: the RFC 2136 module builds records from zone-file text with no list of types, so CERT and PTR pass. Spike 15 read its source; running it is still open.
- Good: libdns and its modules are MIT-licensed.
- Bad: the RFC 2136 module reads the zone by AXFR, so the issuer's key needs zone-transfer rights besides updates.
- Bad: each provider module needs its own check. Cloudflare's sends CERT in a form its API rejects, so it needs an upstream change first.

## Options compared

- Several destinations: more credentials and more code, for a zone that lives in one place.
- Own RFC 2136 code: works, but every provider would then be certsync's to write.

## More information

- [libdns rfc2136 module](https://github.com/libdns/rfc2136)
