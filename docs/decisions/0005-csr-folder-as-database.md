---
status: accepted
date: 2026-12-12
decided-in: RFC 12 in the first backlog; the issuance record from the maintainer's review of https://github.com/RemkoMolier/certsync/pull/12
---

# 0005: Use the CSR folder as the issuer's database

## Context and problem

The issuer must know which certificates to get and keep: for which keys, with which names. It takes that from edge hosts, yet nothing may connect to it. Where does the issuer keep that list, and how does it change?

## Decision drivers

- Nothing listens on the issuer ([SEC-17](../standards/security-review.md#network)).
- People can see and fix the list by hand.
- The fewest moving parts.

## Options considered

1. A local folder of CSR files, read through Go's `io/fs`: the folder is the database, and each file a record.
2. A database, such as SQLite, with commands to add and remove CSRs.
3. An API on the issuer, in front of either.

## Decision

Chosen: option 1. The folder holds what the issuer should serve; the issuer's zone shows what it has published, and each run brings the zone in line with the folder. Beside them, the issuer keeps an issuance record: a folder of its own with every certificate and chain it got from Let's Encrypt, written before it publishes them and kept until each certificate expires, and each order's URL with its CSR's HASH, from when the order is created until its certificate is fetched or the order is dropped. CSRs live only in the folder. It holds no keys, and only the issuer's own user may write to it, so it never sits on the share that carries CSRs. It publishes from that record, so a publish that failed, or a CA record that broke, is redone without a new order ([RN-13](../standards/record-names.md#ca-certificates)); nothing in it whose key is revoked is ever published again. It orders a certificate for a CSR only when the record holds none that is valid and not yet due for renewal, and a renewal, ordered in the window ARI suggests, names the certificate it replaces, which Let's Encrypt then exempts from its rate limits. On a later run, it fetches the certificate of every kept order that was already issued, whatever its CSR's state, so a certificate it never received still reaches the record and can be revoked; the certificate carries its own key. It asks to finalise a kept order only while its CSR is still in the folder and its key isn't revoked. An order it has asked to finalise, even with no answer yet, it keeps until the order reaches a final state, and fetches its certificate if one was issued. Only an order it never asked to finalise is dropped, since a removed CSR has retired that certificate.

- Each CSR file is one certificate. Its names come from the CSR itself; there is no separate list of names. The issuer checks each CSR's signature, key and names, and each certificate it gets back against its CSR, before publishing ([SEC-19](../standards/security-review.md#what-certsync-may-write), [RN-1](../standards/record-names.md#names)).
- File names only need to be unique: the issuer works out each CSR's HASH from its contents, and two files holding the same CSR count as one. Subfolders are allowed, to group CSRs.
- Adding a file asks for a certificate; removing it retires the certificate, whose records the next run removes. The issuer retires certificates only after reading the whole folder without error, where a file that isn't a CSR counts as an error, and retires none from a folder that is missing, unreadable or empty, since an unmounted folder looks empty ([SEC-9](../standards/security-review.md#what-certsync-may-write)). Revoking is separate, through the `revoked/` folder, and finds every certificate in the issuance record for that key, published or not.
- How a file reaches the folder is outside certsync: by hand, a script, configuration management or a synced share.
- A name is ordered only if its zone has the challenge CNAME ([ADR 0002](0002-single-issuer-zone.md)), so a CSR can't add names to what the issuer serves.

### Consequences

- Good: no listener, no schema, and nothing hidden: `ls` shows what the issuer serves, and any file tool edits it.
- Good: `io/fs` lets another store, such as a Git repository, be plugged in later without changing the issuer.
- Good: a failed publish or a broken chain costs no new order, and revocation finds every certificate the issuer got.
- Bad: carrying CSRs is the operator's job.
- Bad: the issuer keeps local state besides the zone, its issuance record, which moves with the CSR folder, the revocation list and the account key when the issuer does.
- Bad: losing the record costs every CSR a new order without ARI, each counted against Let's Encrypt's limit of five certificates for the same names a week, and revocation then falls back to the key index in DNS and Certificate Transparency logs. A backup avoids both.
- Bad: emptying the folder retires nothing, so the last certificate's records are removed by hand.
- Bad: a folder that reads without error but is incomplete, such as a share half-way through a sync or stale files under a mount point whose share isn't mounted, retires every certificate whose CSR it lacks. Once the files are back, the issuer publishes those that haven't expired again from its issuance record, without a new order.
- Bad: write access to the folder authorises issuing, for a key of the writer's choice, for every name that has the CNAME. Only trusted parties may write to it; a share every edge host can write to would let one compromised host get certificates for all delegated names. The [security model](../explanation/security-model.md) says so.

## Options compared

- A database: hides the list, and needs commands to change it.
- An API: something must listen, which SEC-17 rules out.

## More information

- [Security model](../explanation/security-model.md)
