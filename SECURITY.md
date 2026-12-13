# Security policy

## Reporting a vulnerability

Please report vulnerabilities privately, through GitHub's [private vulnerability reporting](https://github.com/RemkoMolier/certsync/security/advisories/new) for this repository. Don't open a public issue, pull request or discussion about it.

Include what you found, how to reproduce it, and what an attacker could do with it. You will get an answer within seven days. Once a fix is released, the advisory is published with credit to you, unless you'd rather stay anonymous.

## Supported versions

certsync has no release yet. Once it does, the latest minor release gets security fixes; older releases don't.

| Version | Supported |
| --- | --- |
| none released | not applicable |

## What counts

certsync handles certificates, an ACME account key and a DNS update key, so these matter most:

- a way to get a certificate installed on a host that does not hold its private key, or for names it did not ask for;
- a way to make the issuer write outside its own zone, or with more than its credential should allow;
- private keys or credentials that end up in logs, the metrics file, DNS or release artifacts.

The [security model](docs/explanation/security-model.md) describes what the design already accepts, such as an attacker who controls DNS answers stalling renewals.
