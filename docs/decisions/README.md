# Decisions

Architecture decision records (ADRs), one per decision, in the shape of [MADR](https://adr.github.io/madr/). Each file is named `NNNN-title.md`, numbered in the order decisions were made. Start a new one from the [template](template.md).

A decision is proposed and discussed as an RFC issue first. Only an accepted one is committed here. An ADR is never rewritten afterwards: a new decision supersedes it, and the old one says so in its `status`.

An ADR or standard settled with the maintainer in the initial design, before this repository and its RFC issues existed, says so in its `decided-in`, or names the RFC of the first backlog it came from; later ones name their RFC issue.

| ADR | Decision | Status |
| --- | --- | --- |
| [0001](0001-deliver-certificates-through-dns.md) | Deliver certificates to clients through DNS | accepted |
| [0002](0002-single-issuer-zone.md) | Publish certificates and answer challenges in a single issuer zone | accepted |
| [0003](0003-identify-each-csrs-certificate.md) | Identify each CSR's certificate uniquely | accepted |
| [0004](0004-look-up-by-key-certificate-and-name.md) | Look up certificates by key, by certificate and by domain name | accepted |
| [0005](0005-csr-folder-as-database.md) | Use the CSR folder as the issuer's database | accepted |
