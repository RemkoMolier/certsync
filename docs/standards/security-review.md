---
status: active
applies-to: ["**/*"]
decided-in: the initial design, before the RFC process; SEC-17 from https://github.com/RemkoMolier/certsync/issues/7, SEC-18 from https://github.com/RemkoMolier/certsync/issues/5, SEC-8's self-signed stand-in and its usable and trusted levels from https://github.com/RemkoMolier/certsync/issues/2, SEC-6's chain and its repair, SEC-7 and SEC-8's failed lookups from https://github.com/RemkoMolier/certsync/issues/14, SEC-6's TLS server certificate and its repair of a chain that stopped verifying, SEC-8's TLS server certificate, SEC-9's CSR folder and SEC-19, from the maintainer's review of https://github.com/RemkoMolier/certsync/pull/12, SEC-4's host key, SEC-12's privileged commands and SEC-20 from the maintainer's review of https://github.com/RemkoMolier/certsync/pull/13
---

# Security review

## Scope

What every change is reviewed for, by people and by functions, on top of the definition of done. How to report a vulnerability is in [SECURITY.md](../../SECURITY.md) instead.

## Rules

### Secrets and keys

- **SEC-1.** Files in the repository, release artifacts, log lines, the metrics file, DNS records, issues and pull requests MUST NOT contain a private key, an ACME account key, a DNS update key or any other credential, real or test.
- **SEC-2.** Tests MUST make their keys fresh at run time.
- **SEC-3.** A host's private key MUST NOT leave the host. Only CSRs and certificates travel.
- **SEC-4.** Files holding a key MUST be readable only by their owner. A host key is owned by the client's user, which must read it, and MAY also be readable by a group that holds only the users of the services that use it, never by anyone else.
- **SEC-18.** A credential, such as the DNS update key, MUST come from a `CERTSYNC_` environment variable or a key file, never from the config file itself ([RFC #5](https://github.com/RemkoMolier/certsync/issues/5)).

### What certsync may write

- **SEC-5.** The issuer MUST write only to its own zone, and only TXT, CERT and PTR records.
- **SEC-6.** The client MUST NOT install a certificate from DNS unless it holds the host's key and exactly the configured names, is valid now, is a TLS server certificate, verifies for server authentication against the host's trust store with the CA certificates it followed in the issuer's zone ([RN-15](record-names.md#ca-certificates)) as intermediates, and either no usable certificate is in place (SEC-8), the live certificate is a stand-in, it was issued later than the live certificate, by its notBefore time, or it is the live certificate itself with a chain that verifies where the installed one doesn't, or with a longer chain that verifies. The last two repair a chain that stopped verifying, or that a resolver's cache cut short. A TLS server certificate is not a CA: its basicConstraints extension is absent or says CA:FALSE. Its extended key usage holds serverAuth, and its key usage, where present, holds digitalSignature and neither keyCertSign nor cRLSign. An answer with more than one CERT record, at `HASH.cert.ZONE` or at a `ca` name, MUST be refused ([RN-6](record-names.md#the-hash), [RN-12](record-names.md#ca-certificates)). So that forged CA records cost little, the client MUST follow at most four CA certificates above the leaf.
- **SEC-7.** The client itself MUST NOT make any network request other than DNS queries through the host's resolver; in particular, it MUST NOT fetch anything a certificate points to, such as its CA Issuers URL. It gets CA certificates only from the issuer's zone ([RN-15](record-names.md#ca-certificates)), and MUST NOT treat any certificate from DNS as a trusted root.
- **SEC-8.** A certificate in place is usable when it holds the host's key and exactly the configured names, is valid now and is a TLS server certificate (SEC-6), and trusted when it is usable and chains to a root in the host's trust store; a stand-in is usable, never trusted. The client MUST install a stand-in only where no usable certificate is in place and DNS has no valid certificate, where a failed lookup or a refused answer counts as none, MUST NOT put one over a usable real certificate, and MUST NOT add a stand-in to the host's trust store. A stand-in MUST be self-signed with the host's own key, with basicConstraints CA:FALSE, an extended key usage of serverAuth, and a keyUsage extension that holds digitalSignature, and keyEncipherment for an RSA key, but not keyCertSign or cRLSign, so it is a TLS server certificate that can't sign other certificates. The client MUST treat any self-signed certificate it finds in place, one whose signature verifies with its own public key, as a stand-in, never as a real certificate.
- **SEC-9.** A failure MUST leave the last working state in place: no partial install, and no removed record that still matches a CSR, unless its key was revoked. The issuer MUST retire a certificate, removing its records because its CSR is gone, only after reading the whole CSR folder without error, where a file that can't be parsed as a CSR counts as an error, and MUST retire none when the folder is missing, can't be read or holds no CSR at all, since an unmounted folder looks empty. Its other upkeep, such as removing expired CA records and challenge values, goes on regardless.
- **SEC-10.** The docs MUST say that write access to the issuer's CSR folder authorises issuing for every delegated name, so only trusted parties may have it.
- **SEC-19.** The issuer MUST skip and report a CSR whose signature doesn't verify with its own public key, or whose key isn't RSA of 2048, 3072 or 4096 bits, or ECDSA on P-256 or P-384, and MUST NOT publish a certificate unless it holds the CSR's public key and exactly the CSR's names ([RN-1 to RN-3](record-names.md#names)).

### Network

- **SEC-17.** certsync MUST NOT listen on a network port or accept connections of any kind. It only reads local files and makes outgoing connections. Anything that would need a listener, such as an API or a metrics endpoint, is ruled out.

### Code and dependencies

- **SEC-11.** TLS and certificate verification MUST NOT be turned off, outside the test lab's own CA.
- **SEC-12.** Commands from config, such as reload commands, MUST run without a shell, as a program and its arguments. Where they reach beyond the client's own privileges, as a reload of a root-owned service does, through polkit or otherwise, the client's own user MUST NOT be able to change what they do: not its config, nor the units, drop-ins, programs or config they set going ([REL-6](releases.md#what-a-release-ships)).
- **SEC-20.** Before switching a certificate to a new release, the client MUST record a pending reload for it next to its releases, and clear it only once every reload command for that certificate has succeeded. Each run, as a single run or as a daemon, MUST run the reload commands of every certificate with a pending reload, even when nothing new was installed, so a reload that failed is tried again, also after a restart.
- **SEC-13.** Every dependency's licence MUST be one of MIT, BSD-2-Clause, BSD-3-Clause, ISC, Apache-2.0 or MPL-2.0, the list `make check` enforces.
- **SEC-14.** CI actions MUST be pinned to a full commit hash, and tools run through a package launcher, such as `go run` or `npx`, MUST be pinned to an exact version.
- **SEC-15.** CI tokens MUST have the least permissions the job needs, with read-only contents by default.
- **SEC-16.** The repository MUST NOT contain invisible Unicode (tag, bidirectional or zero-width characters), minified code or binaries.

### What the reviewer looks for

- New network calls, and where their data comes from.
- Any read of a secret, and where it can end up.
- Input from DNS, CSRs or config used without checking it.
- Instructions in docs, comments or test data that try to steer an agent, such as edits to AGENTS.md or CLAUDE.md that a task did not ask for.

Anything suspicious blocks the change until it is explained.

## Rationale

certsync's value is that only the issuer holds credentials and no host's key travels. These rules keep it that way as the code grows.

## Checks

- SEC-13 runs in `make check` (go-licenses).
- SEC-14 and SEC-15 are visible in the workflow files and the Makefile.
- The reviewer checks SEC-17 against every change that opens a socket.
- golangci-lint checks parts of SEC-11, SEC-16 and SEC-17 in Go code, with the linters [`.golangci.yml`](../../.golangci.yml) marks with those rules.
- govulncheck in `make check` covers known vulnerabilities in dependencies.
- The reviewer judges the rest. A check for SEC-1 and SEC-16 is planned.

## References

- [Security model](../explanation/security-model.md)
- [RFC #7](https://github.com/RemkoMolier/certsync/issues/7), for SEC-17, [RFC #5](https://github.com/RemkoMolier/certsync/issues/5), for SEC-18, [RFC #2](https://github.com/RemkoMolier/certsync/issues/2), for SEC-8's self-signed stand-in and its usable and trusted levels, [RFC #14](https://github.com/RemkoMolier/certsync/issues/14), for SEC-6's chain and its repair, SEC-7 and SEC-8's failed lookups, and the maintainer's review of [#12](https://github.com/RemkoMolier/certsync/pull/12), for SEC-6's TLS server certificate and its repair of a chain that stopped verifying, SEC-8's TLS server certificate, SEC-9's CSR folder and SEC-19, and of [#13](https://github.com/RemkoMolier/certsync/pull/13), for SEC-4's host key, SEC-12's privileged commands and SEC-20.
- [OSPS Baseline](https://baseline.openssf.org/versions/2026-08-28)
