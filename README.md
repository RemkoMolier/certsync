# certsync

certsync gets Let's Encrypt certificates at home and publishes them in DNS. Each edge host then fetches its own certificate with ordinary DNS lookups, so only the issuer holds credentials, and nothing, the issuer included, accepts a connection.

> **Status: design and bootstrap.** Nothing runs yet. The docs describe the design, and the issues hold the work that comes next.

<!-- diagram:flow:start -->
```mermaid
flowchart LR
  host["Edge host<br/>certsync client"]
  transport["Your CSR transport<br/>by hand, script or share"]
  issuer["Issuer, at home<br/>certsync issuer"]
  le["Let's Encrypt"]
  zone[("Issuer's zone<br/>_certsync.example.net")]
  domain[("The domain's DNS<br/>_acme-challenge.NAME")]
  dnscontrol["Your DNS tooling<br/>such as DNSControl"]

  host -- "1 CSR" --> transport
  transport -- "2 CSR file" --> issuer
  issuer -- "3 order" --> le
  issuer -- "4 challenge TXT,<br/>then CERT and PTR" --> zone
  dnscontrol -- "one CNAME per name" --> domain
  domain -. "CNAME" .-> zone
  le -- "5 checks the challenge<br/>through the CNAME" --> domain
  host -- "6 resolves HASH.cert<br/>and KEYID.ca" --> zone
```
<!-- diagram:flow:end -->

## How it works

1. **A host asks.** `certsync client add` writes a certificate's config on the host and a CSR for the host's own key. The private key never leaves the host.
2. **The CSR travels.** You carry the CSR file into the issuer's folder by any means you trust. That folder is the issuer's database: one file per certificate.
3. **The issuer orders.** It reads the names from the CSR and orders the certificate with the DNS-01 challenge.
4. **The issuer writes only to its own zone.** Each name's `_acme-challenge` record is a CNAME into the issuer's zone, which you publish with your own DNS tooling; certsync only checks that it is there. The issuer answers the challenge there and then publishes the certificate as a CERT record, named by a hash of the key and the names, and the CA certificates above it, except a self-signed root.
5. **Let's Encrypt checks** the challenge by following the CNAME.
6. **The host fetches.** The client works out the same hash, resolves the record, checks the certificate against its key and names and its chain against the roots the host trusts, installs it, and reloads its services.

The [architecture](docs/explanation/architecture.md) explains each part, and the [security model](docs/explanation/security-model.md) explains what an attacker who controls DNS answers can and cannot do.

## Quick start

There is no quick start yet. It arrives with the test lab: Pebble and Knot in containers, so the whole flow runs on one machine.

## Documentation

The docs follow [Diátaxis](https://diataxis.fr/):

- [Tutorials](docs/tutorials/): a first run in the test lab (planned).
- [How-to guides](docs/how-to/): setting up the issuer's zone, the CNAMEs, CAA and a client (planned).
- [Reference](docs/reference/): config files, the record format and the command line (planned; the record format is in the [record names standard](docs/standards/record-names.md)).
- [Explanation](docs/explanation/): the architecture and the security model.
- [Decisions](docs/decisions/): the ADRs behind the design.
- [Standards](docs/standards/): the rules every change follows.
- [Runbooks](docs/runbooks/): what to do when an alert fires.

## Security baseline

certsync declares [OSPS Baseline](https://baseline.openssf.org/versions/2026-08-28) level 1. To report a vulnerability, see [SECURITY.md](SECURITY.md).

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. Every pull request needs an issue that states the problem, and `make check` must pass.

## Licence

Apache-2.0. See [LICENSE](LICENSE).
