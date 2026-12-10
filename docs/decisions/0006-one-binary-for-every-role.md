---
status: accepted
date: 2026-12-10
decided-in: RFC 13 in the first backlog, narrowed by https://github.com/RemkoMolier/certsync/issues/6
---

# 0006: One binary for every role

## Context and problem

certsync has two roles today, the issuer at home and the client on every edge host, and tools that more than one role needs, such as making a CSR. More may follow. Is that one program or several?

## Decision drivers

- One build, one version, one thing to verify.
- Issuer and client compute record names from the same code, so they can't drift.
- Simple to install and to test.

## Options considered

1. One static binary, `certsync`, in which every role and tool is a command.
2. A separate binary per role.

## Decision

Chosen: option 1. Every role and tool, now or later, is a command of the one `certsync` binary, such as `certsync issuer` or `certsync csr`. The reference docs list the commands; adding one changes them, not this decision. Only a second binary would need a new ADR.

How each release ships the binary for its use cases, as plain binaries, Debian packages per role and an image of the issuer, is set in the [releases standard](../standards/releases.md).

### Consequences

- Good: the record-name code is shared by issuer and client by construction.
- Good: `certsync csr` works on any host that has the binary.
- Bad: every host carries the issuer's code, unused. The binary stays small enough for that not to matter.

## Options compared

- A binary per role: several builds and versions to keep in step, for no gain on hosts that need one part.
