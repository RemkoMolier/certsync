# Decisions

Architecture decision records (ADRs), one per decision, in the shape of [MADR](https://adr.github.io/madr/). Each file is named `NNNN-title.md`, numbered in the order decisions were made. Start a new one from the [template](template.md).

A decision is proposed and discussed as an RFC issue first. Only an accepted one is committed here. An accepted ADR's text is never rewritten. A dated note under its final **Notes** heading may correct a fact or clarify how the decision applies, as long as it doesn't change what was decided. Each note starts with the date it was added and a link to its issue:

```markdown
## Notes

- **YYYY-MM-DD, [#NN](https://github.com/RemkoMolier/certsync/issues/NN):** The corrected fact, or how the decision applies.
```

An ADR with no **Notes** heading gets one at its end with its first note. A note leaves the front matter as it is: the note itself names its issue.

A change to what was decided still needs an RFC, and a new ADR that supersedes the old one; the old one says so in its `status`.

An ADR or standard settled with the maintainer in the initial design, before this repository and its RFC issues existed, says so in its `decided-in`, or names the RFC of the first backlog it came from; later ones name their RFC issue.

| ADR | Decision | Status |
| --- | --- | --- |
| [0001](0001-deliver-certificates-through-dns.md) | Deliver certificates to clients through DNS | accepted |
| [0002](0002-single-issuer-zone.md) | Publish certificates and answer challenges in a single issuer zone | accepted |
| [0003](0003-identify-each-csrs-certificate.md) | Identify each CSR's certificate uniquely | accepted |
| [0004](0004-look-up-by-key-certificate-and-name.md) | Look up certificates by key, by certificate and by domain name | accepted |
| [0005](0005-csr-folder-as-database.md) | Use the CSR folder as the issuer's database | accepted |
| [0006](0006-single-binary.md) | Build a single binary | accepted |
| [0007](0007-status-as-metrics-and-logs.md) | Expose status as metrics in a file and as structured logs | accepted |
| [0008](0008-run-once-or-as-daemon.md) | Run once by default, as a daemon on request | accepted |
| [0009](0009-stand-in-until-the-real-certificate.md) | Install a stand-in certificate until the real one arrives | accepted |
