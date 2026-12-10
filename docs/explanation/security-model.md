# Security model

certsync moves only public data, keeps each secret in one place, and makes the client check everything it gets from DNS. This page says what travels, who holds which key, and what an attacker can and cannot do.

## What travels

| Data | From | To | Secret? |
| --- | --- | --- | --- |
| CSR | edge host | issuer's CSR folder | no: a public key and names |
| Challenge TXT value | issuer | issuer's zone | no, and gone after the order |
| Certificate | issuer | issuer's zone, then edge host | no: certificates are public, and every one is in Certificate Transparency logs anyway |
| Intermediate certificate | the CA Issuers URL | edge host | no |

No private key and no credential travels. A host's private key never leaves the host.

## Who holds which key

| Key | Held by | Can do | Limited by |
| --- | --- | --- | --- |
| Host private key | each edge host, readable by its owner only | use the host's certificates | never leaves the host |
| ACME account key | issuer | order and revoke certificates for names whose challenge it can answer | CAA `accounturi` pins issuance to this account |
| Zone update key (TSIG) | issuer | write TXT, CERT and PTR in the issuer's zone, and transfer it | the DNS server's policy: those types, that zone, nothing else |
| DNSControl credentials | the operator | change the domains' zones | outside certsync |

### The issuer is the one target worth attacking

Whoever controls the issuer can answer challenges for every name that points a CNAME at its zone, and so get certificates for those names. That power is bounded:

- **Only delegated names.** A name without the `_acme-challenge` CNAME into the issuer's zone is out of reach.
- **Only through the issuer's account,** where a name's CAA record carries `accounturi` and `validationmethods=dns-01`.
- **Only the issuer's own zone.** Its update key cannot touch the domains' zones, so it cannot add CNAMEs for new names, change A records, or read anything else.
- **Every certificate is public.** Certificate Transparency logs show each one, so misuse can be found.

That is why nothing connects to the issuer: it only reads a local folder and makes outgoing connections.

## A forged or withheld DNS answer

The client looks up its certificate through the host's ordinary resolver. An attacker who controls those answers can:

- **Withhold or delay** the record, so renewals stall. The client keeps what it has, the status file shows the age of the installed certificate, and an alert fires a third of the lifetime before expiry. Signing the issuer's zone with DNSSEC, and a short negative-answer TTL, make this harder.
- **Replay an older certificate.** The client ignores it, because it installs only a certificate newer than the live one.

They cannot get a bad certificate installed. The client installs a certificate only if:

1. it holds the host's own public key, so it is useless without the private key, which never left the host;
2. it carries exactly the configured names, no more and no fewer;
3. it is valid now;
4. it chains to a root the host trusts;
5. it is newer than the live one.

A forged record fails at least one of these, so the client changes nothing and reports it.

## Failure keeps what works

- The issuer removes a record only when no CSR matches it any more, so a failed run never takes a working certificate away.
- The client writes each certificate as a new release and switches to it with one rename, so a service never sees a half-written file. The two releases before it stay, for rollback.
- A stand-in certificate goes only where nothing was installed, never over a real one.

## Revocation

Deleting a CSR only retires its certificate. To revoke, a key's fingerprint goes into the issuer's `revoked/` folder. The issuer then revokes every certificate it published for that key, removes their records, and refuses that key in later CSRs.

## What certsync does not protect against

- A compromised edge host: it holds its own private key, so its certificates are lost with it. Revoke them.
- A compromised operator account in DNSControl or at a DNS provider, which can point a name's CNAME elsewhere.
- Let's Encrypt itself.

See [SECURITY.md](../../SECURITY.md) to report a vulnerability, and the [security review standard](../standards/security-review.md) for the rules every change follows.
