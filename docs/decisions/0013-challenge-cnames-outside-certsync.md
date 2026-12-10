---
status: accepted
date: 2026-12-10
decided-in: https://github.com/RemkoMolier/certsync/issues/3
---

# 0013: Setting up the challenge CNAMEs is not certsync's job

## Context and problem

Every name certsync serves needs its `_acme-challenge` CNAME into ZONE ([ADR 0002](0002-challenges-delegated-by-cname.md)), and a strict CAA record is recommended. These records live in the domains' own zones, which their owner already manages, for example with DNSControl. Who sets them up: certsync, or the owner of the zones?

## Decision drivers

- certsync never writes outside its own zone.
- The owner of a zone decides what is in it, with the tools they already use.
- A CSR alone can't make the issuer serve a new name.

## Options considered

1. The owner of the zones publishes the CNAMEs and CAA records with their own DNS tooling. certsync only checks that the CNAMEs exist.
2. The issuer writes the CNAMEs, or a file of them for DNSControl to load, from its CSRs.

## Decision

Chosen: option 1. Setting up the challenge CNAMEs, and any CAA records, is outside certsync, like every other record in the domains' zones. The issuer only reads them: before ordering, it checks each name's CNAME, and skips and reports a CSR whose names lack one.

The repository shows how to do it, with a how-to and a DNSControl example in `contrib/dnscontrol/`: two helpers, `CERTSYNC_HOST(domain, label)` for one name and `CERTSYNC_DOMAIN(domain)` for a domain's apex, each adding the CNAME and a strict CAA record. They are documentation, not part of certsync.

CAA is looked up from a name towards the root, and the first record found decides ([RFC 8659](https://www.rfc-editor.org/rfc/rfc8659)). So a strict record at a domain's apex also binds names below it that are not certsync's, such as a host's own name, which its own ACME client gets with HTTP-01. Each such name needs a CAA record of its own allowing HTTP-01, or one on a closer parent, such as `hosts.example.net`, that covers the hosts below it.

### Consequences

- Good: certsync needs no access to the domains' zones, and the zones' owner decides which names it may serve.
- Good: whatever DNS tooling the owner uses works.
- Bad: two lists to keep in step, the CSRs and the zones' CNAMEs. The issuer reports any gap.

## Options compared

- Written by the issuer: the issuer would need credentials for the domains' zones, or its input would decide their records through a generated file.

## More information

- [DNSControl's examples](https://github.com/StackExchange/dnscontrol/blob/f82bcfe1e21972e6027b6973f4f7e3edfe43e72e/documentation/examples.md) show functions that return records, as the example helpers do.
- [RFC 8657](https://www.rfc-editor.org/rfc/rfc8657), CAA `accounturi` and `validationmethods`.
