---
status: active
applies-to: [".github/workflows/**", "packaging/**", "Makefile"]
decided-in: https://github.com/RemkoMolier/certsync/issues/6; REL-6's reload grant from the maintainer's review of https://github.com/RemkoMolier/certsync/pull/13
---

# Releases

## Scope

What every release of certsync ships, for which use cases, and where it is published. It doesn't cover how a release is cut by hand; that would be a runbook.

## Rules

### Versions

- **REL-1.** A release MUST come from a signed tag `vX.Y.Z` on `main`, following [SemVer](https://semver.org/).
- **REL-2.** The version bump and the changelog MUST come from the Conventional Commits since the previous release ([commits standard](commits.md)).

### What a release ships

- **REL-3.** A release MUST ship static `certsync` binaries for Linux on amd64 and arm64, with SHA-256 checksums.
- **REL-4.** A release MUST ship three Debian packages for each architecture, built with nFPM from those same binaries:

  | Package | Use case | Installs | Depends on |
  | --- | --- | --- | --- |
  | `certsync` | any host | the binary | |
  | `certsync-client` | an edge host | the client's systemd unit and config directory, and a template for the polkit rule that lets it reload or restart services (REL-6) | `certsync` |
  | `certsync-issuer` | the issuer at home | the issuer's systemd unit, its CSR and revoked folders, its issuance record, writable only by the issuer's user, and a folder for its ACME account key and run lock | `certsync` |

- **REL-5.** A release MUST ship an image of the issuer, for running it in a container.
- **REL-6.** Each systemd unit MUST run its daemon as its own system user, with systemd's sandboxing options on. Where a daemon needs more, such as the client running reload commands for root-owned services, its package MUST ship what lets the administrator grant exactly that and no more. For the client, that is a template for a polkit rule that lists no unit and sits outside polkit's rules folders, so it grants nothing until the administrator fills it in and installs it as root, allowing `org.freedesktop.systemd1.manage-units` only for the units the administrator lists and only the `reload`, `restart` and `reload-or-try-restart` verbs. That needs polkit 0.106 or later, since older versions can't match a unit; sudo is ruled out, since the unit's `NoNewPrivileges=` blocks it. The client's user MUST NOT be able to write that grant, the units or their drop-ins, any program or config a reload or restart of them runs as root, or the client's config.
- **REL-7.** Every artifact MUST carry build provenance, such as a GitHub artifact attestation.
- **REL-13.** All artifacts MUST be built once, from the tagged commit, by the release workflow.

### Where it is published

- **REL-8.** Binaries, checksums and Debian packages MUST be attached to the GitHub release.
- **REL-9.** The Debian packages MUST also be published to a signed apt repository on the project's GitHub Pages site, so hosts can `apt install` and `apt upgrade`.
- **REL-10.** The apt repository MUST be signed with an OpenPGP key used for nothing else, with an expiry date. Its private key MUST live only as a secret of a protected GitHub environment that only the release workflow can use. Its public key and fingerprint MUST be on the Pages site and in the README.
- **REL-11.** The apt repository MUST keep only as many recent versions as fit well within GitHub Pages' 1 GB limit; older packages stay attached to their releases.
- **REL-12.** If signing or deploying fails, the release workflow MUST fail and leave the published apt repository as it was.

## Rationale

One binary ([ADR 0006](../decisions/0006-single-binary.md)) is shipped in the shapes its use cases need: a host installs only the package for the role it runs, and the issuer can also run in a container. Everything stays on GitHub. GitHub's own package registry doesn't host Debian packages, so the apt repository lives on Pages, which is [limited to 1 GB, with a soft 100 GB of traffic a month](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits). Signing and provenance let hosts check what they install.

Rejected: Debian packages on releases only, which gives no `apt upgrade`, so hosts fall behind; and a hosted package service, which is another account with its own limits, outside GitHub.

## Checks

The release workflow, once it exists, carries out REL-1 to REL-13. A function that checks a published release has every artifact in REL-3 to REL-5 is planned. Rotating the signing key needs a runbook.

## References

- [RFC #6](https://github.com/RemkoMolier/certsync/issues/6), which set this standard, and the maintainer's review of [#13](https://github.com/RemkoMolier/certsync/pull/13), for REL-6's reload grant.
- RFCs 13 and 16 of the first backlog, which decided the packages and the apt repository.
