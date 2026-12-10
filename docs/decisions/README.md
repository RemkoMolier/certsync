# Decisions

Architecture decision records (ADRs), one per decision, in the shape of [MADR](https://adr.github.io/madr/). Each file is named `NNNN-title.md`, numbered in the order decisions were made. Start a new one from the [template](template.md).

A decision is proposed and discussed as an RFC issue first. Only an accepted one is committed here. An ADR is never rewritten afterwards: a new decision supersedes it, and the old one says so in its `status`.

| ADR | Decision | Status |
| --- | --- | --- |
| [0001](0001-certificates-as-cert-records.md) | Publish certificates as CERT records in DNS | accepted |
| [0002](0002-challenges-delegated-by-cname.md) | Delegate each challenge by CNAME to the issuer's zone | accepted |
| [0003](0003-records-named-by-a-hash.md) | Name each certificate's record by a hash of its key and names | accepted |
| [0004](0004-ptr-index-by-name.md) | Keep a PTR index of certificates by name | accepted |
| [0005](0005-one-libdns-destination.md) | Write to exactly one DNS destination, through libdns | accepted |
| [0006](0006-x-crypto-acme.md) | Use golang.org/x/crypto/acme rather than lego | accepted |
| [0007](0007-json-config-with-env-values.md) | Configure with JSON, taking `$` values from the environment | accepted |
| [0008](0008-csr-folder-is-the-interface.md) | The CSR folder is the issuer's only interface | accepted |
| [0009](0009-one-binary-three-packages.md) | One binary, three Debian packages and a container image | accepted |
| [0010](0010-status-files-and-alerts.md) | Report status in files, and alert on stuck renewals | accepted |
| [0011](0011-apt-repository-on-github-pages.md) | Publish the Debian packages in a signed apt repository on GitHub Pages | accepted |
| [0012](0012-run-once-and-stand-in.md) | Run once by default, and put a stand-in certificate in place on first start | accepted |
| [0013](0013-challenge-cnames-outside-certsync.md) | Setting up the challenge CNAMEs is not certsync's job | accepted |
