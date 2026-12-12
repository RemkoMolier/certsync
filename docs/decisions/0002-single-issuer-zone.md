---
status: accepted
date: 2026-12-10
decided-in: the initial design, before the RFC process (see the README), and https://github.com/RemkoMolier/certsync/issues/3 for who sets up the CNAMEs
---

# 0002: Publish certificates and answer challenges in a single issuer zone

## Context and problem

The issuer publishes certificates in DNS ([ADR 0001](0001-deliver-certificates-through-dns.md)), and answers the DNS-01 challenge, which Let's Encrypt checks at `_acme-challenge.NAME` in each domain's own zone. The domains sit at several DNS providers, each with its own account and credentials, and their owner already manages them, for example with DNSControl. Where does the issuer write, without holding all those credentials, and who sets up what in the domains' zones?

## Decision drivers

- The issuer holds one credential, as narrow as possible.
- certsync never writes outside its own zone; the owner of a zone decides what is in it, with the tools they already use.
- Adding a name stays an ordinary DNS change, with any DNS provider.
- A CSR alone can't make the issuer serve a new name.

## Options considered

1. A single zone, ZONE, that only the issuer writes to, for both the certificates and the challenge answers. Each name's `_acme-challenge` is a CNAME to `NAME.challenge.ZONE`, published by the zones' owner; the issuer only checks it.
2. The issuer holds a credential for every provider, and writes challenges and certificates in each domain's own zone, as DNSControl's old `get-certs` did for challenges.
3. As option 1, but the issuer writes the CNAMEs itself, or a file of them for DNSControl to load, from its CSRs.
4. HTTP-01 on each edge host.

## Decision

Chosen: option 1. Let's Encrypt follows the CNAME when it checks a challenge, as [Let's Encrypt](https://letsencrypt.org/docs/challenge-types/) and the [EFF](https://www.eff.org/deeplinks/2018/02/technical-deep-dive-securing-automation-acme-dns-challenge-validation) describe. The issuer then needs one key, for one zone. Where the DNS server supports it, as Knot and BIND do for RFC 2136 keys, the key is further limited to TXT, CERT and PTR updates plus zone transfers; most provider APIs scope a token to a zone only, and the zone is then the limit.

Setting up the CNAMEs, and any CAA records, is not certsync's job. The zones' owner publishes them with their own DNS tooling, like every other record in their zones. The issuer only reads them: before ordering, it checks each name's CNAME, and skips and reports a CSR whose names lack one. The repository will show how, with a how-to and a DNSControl example in `contrib/dnscontrol/`, which are documentation, not part of certsync.

CAA is looked up from a name towards the root, and the first record found decides ([RFC 8659](https://www.rfc-editor.org/rfc/rfc8659)). So a strict record at a domain's apex, pinning the issuer's account and DNS-01, also binds names below it that are not certsync's, such as a host's own name, which its own ACME client gets with HTTP-01. Each such name needs a CAA record of its own allowing HTTP-01, or one on a closer parent, such as `hosts.example.net`, that covers the hosts below it.

A name and its wildcard share one challenge name: `_acme-challenge.example.org` answers for both `example.org` and `*.example.org`. So one CNAME delegates both, and the issuer can get a wildcard for every name it may serve. Only CAA tells them apart: for a wildcard, an `issuewild` property decides where there is one, and `issue` otherwise, so an owner who wants no wildcard from the issuer sets `issuewild` to refuse it.

### Consequences

- Good: one narrow credential, and no domain provider's credential on the issuer.
- Good: the zones' owner decides which names certsync may serve. An issuer that follows these rules orders no name without the CNAME, so the CNAME is also the gate.
- Bad: the CNAME gates only new challenges. A compromised issuer can still get certificates for a name its ACME account already holds an authorization for, until that expires; a CAA record that no longer allows the account is what stops it ([security model](../explanation/security-model.md)).
- Good: whatever DNS tooling the owner uses works.
- Bad: two lists to keep in step, the CSRs and the zones' CNAMEs. The issuer reports any gap.
- Bad: anyone can see which domains point into ZONE. Nothing in it is secret.
- Bad: a wildcard and its base name share one challenge name, `example.org.challenge.ZONE`, so the issuer must add and remove only its own TXT values.

## Options compared

- Credentials per provider: many powerful credentials in one place, and `IGNORE` rules in every domain.
- The issuer writing the CNAMEs: it would need credentials for the domains' zones, or its input would decide their records through a generated file.
- HTTP-01: needs each name to reach a host on port 80, rules out wildcards, and puts an ACME client on every host.

## More information

- [acme-dns](https://github.com/joohoi/acme-dns) is prior art for a zone that only answers challenges.
- [DNSControl's examples](https://github.com/StackExchange/dnscontrol/blob/f82bcfe1e21972e6027b6973f4f7e3edfe43e72e/documentation/examples.md) show functions that return records, as the planned example helpers will.
- [RFC 8657](https://www.rfc-editor.org/rfc/rfc8657), CAA `accounturi` and `validationmethods`.
- [Security model](../explanation/security-model.md)
