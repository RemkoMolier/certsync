---
status: accepted
date: 2026-12-10
decided-in: RFC 12 in the first backlog
---

# 0008: The CSR folder is the issuer's only interface

## Context and problem

The issuer takes CSRs from edge hosts, yet nothing may connect to it. How do CSRs reach it, and where do a certificate's names come from?

## Decision drivers

- Nothing listens on the issuer.
- People can see and fix the state by hand.
- The fewest moving parts.

## Options considered

1. A local folder of CSR files, read through Go's `io/fs`.
2. A database, such as SQLite, with commands to add and remove CSRs.
3. An API on the issuer.

## Decision

Chosen: option 1.

- Each CSR file is one certificate. Its names come from the CSR itself; there is no separate list of names.
- File names only need to be unique: the issuer works out each CSR's HASH from its contents, and two files holding the same CSR count as one. Subfolders are allowed, to group CSRs.
- Adding a file asks for a certificate; removing it retires the certificate, whose records the next run removes. Revoking is separate, through the `revoked/` folder.
- How a file reaches the folder is outside certsync: by hand, a script, configuration management or a synced share.
- A name is ordered only if its zone has the challenge CNAME ([ADR 0013](0013-challenge-cnames-outside-certsync.md)), so a CSR can't add names to what the issuer serves.

### Consequences

- Good: no listener, no schema, and nothing hidden: `ls` shows what the issuer serves.
- Good: `io/fs` lets a Git-backed filesystem be plugged in later without changing the issuer.
- Bad: carrying CSRs is the operator's job.
- Bad: write access to the folder authorises issuing, for a key of the writer's choice, for every name that has the CNAME. Only trusted parties may write to it; a share every edge host can write to would let one compromised host get certificates for all delegated names. The [security model](../explanation/security-model.md) says so.

## Options compared

- Database: hides the state, and needs commands to change it.
- API: something must listen, which the security model rules out.

## More information

- [Security model](../explanation/security-model.md)
