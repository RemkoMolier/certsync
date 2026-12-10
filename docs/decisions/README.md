# Decisions

Architecture decision records (ADRs), one per decision, in the shape of [MADR](https://adr.github.io/madr/). Each file is named `NNNN-title.md`, numbered in the order decisions were made. Start a new one from the [template](template.md).

A decision is proposed and discussed as an RFC issue first. Only an accepted one is committed here. An ADR is never rewritten afterwards: a new decision supersedes it, and the old one says so in its `status`.

| ADR | Decision | Status |
| --- | --- | --- |
| [0001](0001-certificates-as-cert-records.md) | Publish certificates as CERT records in DNS | accepted |
| [0002](0002-challenges-delegated-by-cname.md) | Delegate each challenge by CNAME to the issuer's zone | accepted |
| [0003](0003-records-named-by-a-hash.md) | Name each certificate's record by a hash of its key and names | accepted |
| [0004](0004-ptr-index-by-name.md) | Keep a PTR index of certificates by name | accepted |
| [0005](0005-csr-folder-is-the-database.md) | The CSR folder is the issuer's database | accepted |
| [0006](0006-one-binary-for-every-role.md) | One binary for every role | accepted |
| [0007](0007-status-as-metrics-and-logs.md) | Expose status as metrics in a file and as structured logs | accepted |
| [0008](0008-one-run-by-default.md) | One run by default, a daemon on request | accepted |
| [0009](0009-always-a-certificate-in-place.md) | The client always puts a certificate in place, so dependent services can start | accepted |
