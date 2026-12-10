---
status: accepted
date: 2026-12-10
decided-in: RFC 13 in the first backlog, narrowed by https://github.com/RemkoMolier/certsync/issues/6
---

# 0006: One binary for every role

## Context and problem

certsync has two roles, the issuer at home and the client on every edge host, and a few commands both need, such as making a CSR. Is that one program or several?

## Decision drivers

- One build, one version, one thing to verify.
- Issuer and client compute record names from the same code, so they can't drift.
- Simple to install and to test.

## Options considered

1. One static binary, `certsync`, with `issuer`, `client` and `csr` commands.
2. Separate binaries for the issuer and the client.

## Decision

Chosen: option 1. How each release ships that binary for its use cases, as plain binaries, Debian packages per role and an image of the issuer, is set in the [releases standard](../standards/releases.md).

### Consequences

- Good: the record-name code is shared by issuer and client by construction.
- Good: `certsync csr` works on any host that has the binary.
- Bad: every host carries the issuer's code, unused. The binary stays small enough for that not to matter.

## Options compared

- Separate binaries: two builds and two versions to keep in step, for no gain on hosts that need one part.
