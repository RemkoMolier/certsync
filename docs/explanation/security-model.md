# Security model

certsync moves only public data, keeps each secret in one place, and makes the client check everything it gets from DNS. This page says what travels, who holds which key, and what an attacker can and cannot do.

## What travels

| Data | From | To | Secret? |
| --- | --- | --- | --- |
| CSR | edge host | issuer's CSR folder | no: a public key and names |
| Challenge TXT value | issuer | issuer's zone | no, and gone after the order |
| Certificate | issuer | issuer's zone, then edge host | no: certificates are public, and every one is in Certificate Transparency logs anyway |
| CA certificates above each leaf, except a self-signed root | issuer | issuer's zone, then edge host | no: they are public, and the client checks every chain against the roots the host already trusts |
| PTR indexes, by name and by key | issuer | issuer's zone | no: they list what Certificate Transparency logs already show, and CT search services such as crt.sh find certificates by name and by key |

No private key and no credential travels. A host's private key never leaves the host.

## Who holds which key, and who can ask for a certificate

| Key or access | Held by | Can do | Limited by |
| --- | --- | --- | --- |
| Host private key | each edge host, owned by the client's user, and readable by a group of the services that use it where they must ([SEC-4](../standards/security-review.md#secrets-and-keys)) | use the host's certificates | never leaves the host |
| Write access to the CSR folder | whoever carries CSRs to the issuer | get a certificate, for a key of their choice, for any name that has the challenge CNAME | who can write to the folder, which the transport decides |
| Write access to the issuance record | the issuer's own user only | choose which of the certificates it got are published, hold back renewals, or hide certificates from revocation | the folder's permissions; it holds no keys, and never sits on the share that carries CSRs |
| ACME account key | issuer | order and revoke certificates for names whose challenge it can answer | CAA `accounturi` pins issuance to this account |
| Zone update key (TSIG) | issuer | write TXT, CERT and PTR in the issuer's zone, and transfer it | the DNS server's policy: that zone, and where the server supports it, as Knot and BIND do, those record types only |
| Credentials for the domains' zones | the zones' owner | change the domains' zones, and so which names have the CNAME | outside certsync |

### The CSR folder is where issuing is authorised

The issuer orders a certificate for every valid CSR in its folder whose names all have the challenge CNAME. It does not know who put the file there. So write access to the folder is as good as a certificate for every delegated name:

- **Only trusted parties may write.** Carry CSRs by hand, by a script that runs as a trusted user, or by configuration management. A share that every edge host can write to lets any one compromised host get certificates for all delegated names, with its own key.
- **The domains' zones limit the names.** A CSR can't add a name: one without the CNAME is skipped and reported.
- **Every certificate is public.** Certificate Transparency logs show each one, so a certificate nobody asked for can be found.

### The issuer is the other target

Whoever controls the issuer can answer challenges for every name that points a CNAME at its zone, and so get certificates for those names. That power is bounded:

- **Only delegated names.** For a name without the `_acme-challenge` CNAME into the issuer's zone, the issuer can't answer a new challenge. Removing the CNAME doesn't end issuance at once, though: the CA reuses an authorization the account already holds for the name, at [Let's Encrypt](https://letsencrypt.org/2026/10/07/64-day-certs.html) for up to 30 days today. The CA checks CAA again before such an issuance, so a CAA record that no longer names the issuer's account cuts a compromised issuer off within hours.
- **Only through the issuer's account,** where a name's CAA record carries `accounturi` and `validationmethods=dns-01`.
- **Only the issuer's own zone.** Its update key cannot touch the domains' zones, so it cannot add CNAMEs for new names, change A records, or read anything else.

That is why nothing connects to the issuer: like every part of certsync, it only reads local folders and makes outgoing connections ([SEC-17](../standards/security-review.md#network)).

## A forged or withheld DNS answer

The client looks up its certificate through the host's ordinary resolver. An attacker who controls those answers can:

- **Withhold or delay** the record, or a CA certificate it needs, so renewals stall. The client keeps what it has, and its metrics file records when the installed certificate expires ([STS-5](../standards/status-and-logs.md#metrics)), so the operator's monitoring can warn in time; the example alert rules the repository will ship show one way. If the host's resolver validates DNSSEC and the issuer's zone is signed, an attacker off the path can't forge answers; one who controls the resolver can still withhold them. Withholding the top of a chain can also leave a host serving a shorter chain that some peers can't verify ([ADR 0001](../decisions/0001-deliver-certificates-through-dns.md)).
- **Replay an older certificate.** Where a usable real certificate is in place, the client ignores it, because it replaces one only with a certificate issued later. Elsewhere, the client installs it if it is still valid, even when it was revoked, since the client checks no revocation status and fetches no revocation list ([SEC-7](../standards/security-review.md#what-certsync-may-write)). It still holds only the host's own key and names, so it gains the attacker nothing on the host, but peers that check revocation refuse it.
- **Serve forged CA certificates.** The chain must end at a root the host already trusts, and the client never treats a certificate from DNS as one, so a forged CA certificate fails the chain check. The client itself makes no network request but DNS queries, and never fetches what a certificate points to, such as its CA Issuers URL ([SEC-7](../standards/security-review.md#what-certsync-may-write)), so a forged certificate can't make it reach anywhere else. It follows at most four CA certificates, one at each name, and refuses a name with more than one record ([SEC-6](../standards/security-review.md#what-certsync-may-write)), so a flood of forged records costs it little.

They cannot get a bad certificate installed. The client installs a certificate from DNS only if:

1. it holds the host's own public key, so it is useless without the private key, which never left the host;
2. it carries exactly the configured names, no more and no fewer;
3. it is valid now;
4. it is a TLS server certificate, not a CA, and chains for server authentication to a root the host trusts, through at most four CA certificates from the issuer's zone;
5. no usable certificate is in place, the live certificate is a stand-in, or it was issued later than the live certificate; or it is the live certificate itself, on a chain that verifies where the installed one doesn't, or on a longer one.

A forged record fails at least one of these, so the client installs nothing from DNS and reports it.

### The stand-in

A certificate with nothing usable in place, as on a new host or once the installed one has expired, and no valid certificate in DNS gets a stand-in at once, so its services can start, unless stand-ins are turned off ([ADR 0009](../decisions/0009-stand-in-until-the-real-certificate.md)). The stand-in is self-signed, as Debian's snakeoil certificate is, but with the host's existing key, so it needs no key of its own:

- it goes only where no usable certificate is in place, never over a usable real certificate;
- it is not a CA certificate, so even a user who trusts it by hand trusts nothing else;
- the client treats any self-signed certificate in place as a stand-in, even one made with an earlier key, and never takes it for a real certificate;
- it is never added to the host's trust store;
- any valid certificate from DNS replaces it.

With stand-ins on, the default, a forged record therefore can't keep a new host's services from starting: an invalid record, a refused answer or a failed lookup counts as no certificate. With stand-ins off, a withheld or forged record keeps them down until the real certificate arrives.

## Failure keeps what works

- The issuer removes a certificate's record only when no CSR matches it any more or its key was revoked, and a CA certificate's only once it has expired or been replaced by the one RN-12 prefers for the same key, so a failed run never takes a working certificate away. It writes a certificate's records from the root down to the leaf, so on the authoritative servers every name a client follows already holds its record, and it replaces a CA record in one atomic update, or, where the DNS provider can't, by adding the new one before removing the old. Through resolver caches, the zone is only eventually consistent, so a client can still meet an older CA record or a cached "no such name" for a while ([RN-13](../standards/record-names.md#ca-certificates)).
- The client writes each certificate as a new release and switches to it with one rename, so a service never sees a half-written file. The two releases before it stay, for rollback.

## Revocation

Deleting a CSR only retires its certificate. To revoke a key, it goes on the issuer's revocation list, the `revoked/` folder. The issuer then revokes every certificate in its issuance record for that key, published or not ([ADR 0005](../decisions/0005-csr-folder-as-database.md)); the key index in DNS lists the published ones too ([ADR 0004](../decisions/0004-look-up-by-key-certificate-and-name.md)). It removes their records, never publishes them again, not even to repair a chain, and refuses that key in later CSRs. Removing the records doesn't keep a revoked certificate off a host: until it expires, a forged answer can replay it where nothing usable is in place. A revoked key is refused in later CSRs, so the host makes a new one, and from then on a certificate for the old key fails the client's key check.

## What certsync does not protect against

- A compromised edge host: it holds its own private key, so its certificates are lost with it; revoke them. If it can also write to the CSR folder, it can get certificates for every delegated name, which is why it shouldn't be able to.
- A compromised account in the DNS tooling or at a DNS provider, which can point a name's CNAME elsewhere.
- Let's Encrypt itself.

See [SECURITY.md](../../SECURITY.md) to report a vulnerability, and the [security review standard](../standards/security-review.md) for the rules every change follows.
