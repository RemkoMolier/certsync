---
status: accepted
date: 2026-12-10
decided-in: the design review of 10 December 2026
---

# 0007: Configure with JSON, taking `$` values from the environment

## Context and problem

The issuer needs its zone, its DNS destination and credential, its ACME account and its folders; the client needs its key, its zone and its certificates. Secrets such as the zone's update key should not sit in a file that is easy to copy. How are both configured?

## Decision drivers

- No dependency for parsing.
- Secrets can come from the environment, as systemd credentials or container secrets provide them.
- Familiar to people who already use DNSControl.

## Options considered

1. JSON, where a string value starting with `$` is read from that environment variable, as in DNSControl's `creds.json`.
2. YAML or TOML.
3. Environment variables only.

## Decision

Chosen: option 1. Go reads JSON with its standard library, and the `$` rule keeps secrets out of the file. An unset variable stops the program and names it.

### Consequences

- Good: no parsing dependency, and one rule for secrets everywhere.
- Good: the client's per-certificate files in `client.d/` are small JSON files a command writes, so nobody edits a shared file by hand.
- Bad: JSON has no comments, so the reference docs explain each key.

## Options compared

- YAML or TOML: comments, but a dependency, and YAML's implicit typing surprises people.
- Environment only: awkward for lists, such as certificates with several names and reload commands.

## More information

- [DNSControl's creds.json](https://docs.dnscontrol.org/commands/creds-json)
