---
status: accepted
date: 2026-12-10
decided-in: RFC 13 in the first backlog
---

# 0007: One binary, three Debian packages and a container image

## Context and problem

Operators need to know what to install where: the issuer on one machine at home, the client on every edge host. How is certsync built and packaged?

## Decision drivers

- One build, one version, one thing to verify.
- A host installs only the part it runs.
- Debian and Ubuntu hosts install with `apt`.

## Options considered

1. One static binary, `certsync`, with `issuer`, `client` and `csr` commands, packaged three ways for Debian, plus a container image for the issuer.
2. Separate binaries for the issuer and the client.

## Decision

Chosen: option 1. Releases cover Linux on amd64 and arm64.

| Package | Installs | Depends on |
| --- | --- | --- |
| `certsync` | the binary | |
| `certsync-client` | the client's systemd unit and config directory | `certsync` |
| `certsync-issuer` | the issuer's systemd unit, its CSR and revoked folders, and a folder for its ACME account key and run lock | `certsync` |

The packages are built from the same release, for example with nFPM, and each daemon runs as its own system user with systemd's sandboxing on.

### Consequences

- Good: the record-name code is shared by issuer and client by construction.
- Good: `certsync csr` works on any host with the base package.
- Bad: every host carries the issuer's code, unused. The binary stays small enough for that not to matter.

## Options compared

- Separate binaries: two builds and two versions to keep in step, for no gain on hosts that need one part.

## More information

- [ADR 0009](0009-apt-repository-on-github-pages.md), for where the packages are published.
