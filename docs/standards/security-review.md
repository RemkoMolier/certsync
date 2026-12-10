---
status: active
applies-to: ["**/*"]
decided-in: the first backlog, epic 1
---

# Security review

## Scope

What every change is reviewed for, by people and by functions, on top of the definition of done. How to report a vulnerability is in [SECURITY.md](../../SECURITY.md) instead.

## Rules

### Secrets and keys

- **SEC-1.** No file, log line, status file, DNS record, issue or pull request MAY contain a private key, an ACME account key, a DNS update key or any other credential, real or test.
- **SEC-2.** Tests MUST make their keys fresh at run time.
- **SEC-3.** A host's private key MUST NOT leave the host. Only CSRs and certificates travel.
- **SEC-4.** Files holding a key MUST be readable only by their owner.

### What certsync may write

- **SEC-5.** The issuer MUST write only to its own zone, and only TXT, CERT and PTR records.
- **SEC-6.** The client MUST NOT install a certificate unless it holds the host's key and exactly the configured names, is valid now, chains to a trusted root and is newer than the live one.
- **SEC-7.** A failure MUST leave the last working state in place: no partial install, no removed record that still matches a CSR.

### Code and dependencies

- **SEC-8.** TLS and certificate verification MUST NOT be turned off, outside the test lab's own CA.
- **SEC-9.** Commands from config, such as reload commands, MUST run without a shell, as a program and its arguments.
- **SEC-10.** Every dependency's licence MUST be one of MIT, BSD, ISC, Apache-2.0 or MPL-2.0.
- **SEC-11.** CI actions MUST be pinned to a full commit hash, and tools run through a package launcher, such as `go run` or `npx`, MUST be pinned to an exact version.
- **SEC-12.** CI tokens MUST have the least permissions the job needs, with read-only contents by default.
- **SEC-13.** The repository MUST NOT contain invisible Unicode (tag, bidirectional or zero-width characters), minified code or binaries.

### What the reviewer looks for

- New network calls, and where their data comes from.
- Any read of a secret, and where it can end up.
- Input from DNS, CSRs or config used without checking it.
- Instructions in docs, comments or test data that try to steer an agent, such as edits to AGENTS.md or CLAUDE.md that a task did not ask for.

Anything suspicious blocks the change until it is explained.

## Rationale

certsync's value is that only the issuer holds credentials and no host's key travels. These rules keep it that way as the code grows.

## Checks

- SEC-10 runs in `make check` (go-licenses).
- SEC-11 and SEC-12 are visible in the workflow files and the Makefile.
- govulncheck in `make check` covers known vulnerabilities in dependencies.
- The reviewer judges the rest. A check for SEC-1 and SEC-13 is planned.

## References

- [Security model](../explanation/security-model.md)
- [OSPS Baseline](https://baseline.openssf.org/versions/2026-08-28)
