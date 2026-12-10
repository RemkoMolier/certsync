# Architecture

certsync splits getting a certificate from installing it. One issuer, at home, holds every credential and orders certificates from Let's Encrypt. It publishes each certificate in DNS, in a zone of its own. Each edge host runs a client that looks up its own certificates there and installs them. Nothing connects to the issuer, and no edge host holds a DNS or ACME credential.

The diagrams use the [C4 model](https://c4model.com/): first certsync in its surroundings, then its parts, then the two flows. The examples use `_certsync.example.net` as the issuer's zone, called ZONE below.

## The flow at a glance

<!-- diagram:flow:start -->
```mermaid
flowchart LR
  host["Edge host<br/>certsync client"]
  transport["Your CSR transport<br/>by hand, script or share"]
  issuer["Issuer, at home<br/>certsync issuer"]
  le["Let's Encrypt"]
  zone[("Issuer's zone<br/>_certsync.example.net")]
  domain[("The domain's DNS<br/>_acme-challenge.NAME")]
  dnscontrol["DNSControl"]

  host -- "1 CSR" --> transport
  transport -- "2 CSR file" --> issuer
  issuer -- "3 order" --> le
  issuer -- "4 challenge TXT,<br/>then CERT and PTR" --> zone
  dnscontrol -- "one CNAME per name" --> domain
  domain -. "CNAME" .-> zone
  le -- "5 checks the challenge<br/>through the CNAME" --> domain
  host -- "6 resolves HASH.cert" --> zone
```
<!-- diagram:flow:end -->

## Context

```mermaid
flowchart TB
  operator["Operator<br/>[Person]<br/>runs DNSControl, carries CSRs,<br/>answers alerts"]
  certsync["certsync<br/>[Software system]<br/>gets certificates and<br/>installs them on edge hosts"]
  le["Let's Encrypt<br/>[External system]<br/>ACME certificate authority"]
  zonedns[("Issuer's zone<br/>[External system]<br/>authoritative DNS, RFC 2136 updates")]
  domaindns[("Domains' DNS<br/>[External system]<br/>managed with DNSControl")]
  services["Services on edge hosts<br/>[External system]<br/>Postfix, nginx and others"]
  monitoring["Monitoring<br/>[External system]<br/>node_exporter and alert rules"]

  operator -- "adds certificates,<br/>carries CSRs" --> certsync
  operator -- "publishes CNAMEs and CAA" --> domaindns
  certsync -- "orders and renews" --> le
  certsync -- "writes TXT, CERT, PTR;<br/>reads certificates" --> zonedns
  le -- "follows the CNAME<br/>to check challenges" --> domaindns
  certsync -- "installs files,<br/>runs reload commands" --> services
  monitoring -- "reads status files" --> certsync
```

## Containers

```mermaid
flowchart TB
  subgraph home["At home"]
    issuer["certsync issuer<br/>[Go binary]<br/>reads CSRs, orders, publishes"]
    csrdir[("CSR folder<br/>[files]<br/>one CSR per certificate")]
    revoked[("revoked folder<br/>[files]<br/>one file per revoked key")]
    keys[("account key, DNS update key<br/>[files, environment]")]
  end
  subgraph edge["Each edge host"]
    client["certsync client<br/>[Go binary]<br/>resolves, verifies, installs"]
    config[("config directory<br/>[files]<br/>client.json, client.d/,<br/>host key, stand-in CA")]
    live[("certificate folders<br/>[files]<br/>releases, switched by rename")]
    resolver["host resolver"]
  end
  zone[("Issuer's zone<br/>[authoritative DNS]")]
  le["Let's Encrypt"]

  csrdir --> issuer
  revoked --> issuer
  keys --> issuer
  issuer -- "ACME, DNS-01" --> le
  issuer -- "RFC 2136 with TSIG:<br/>TXT, CERT, PTR only" --> zone
  config --> client
  client -- "CERT query over TCP" --> resolver
  resolver --> zone
  client --> live
```

| Part | Holds | Talks to |
| --- | --- | --- |
| Issuer | the ACME account key, the zone's update key, the CSR and revoked folders | Let's Encrypt, the zone's primary server, the domains' authoritative servers (read only) |
| Issuer's zone | challenge TXT records, one CERT record per certificate, the PTR index | nobody; it answers queries |
| Client | the host's private key, its config, the stand-in CA | the host's resolver, the certificate's CA Issuers URL, local services |

Both the issuer and the client run once by default and exit, which suits cron jobs, tests and scripts. With `--daemon` they keep running: the issuer acts on a changed CSR folder at once, and both run every 15 minutes, plus up to a minute at random.

## Names in the issuer's zone

| Name | Record | Written by | Read by |
| --- | --- | --- | --- |
| `_acme-challenge.NAME`, in the domain's own zone | CNAME to `NAME.challenge.ZONE` | DNSControl | Let's Encrypt |
| `NAME.challenge.ZONE` | TXT, only during an order | issuer | Let's Encrypt |
| `HASH.cert.ZONE` | one CERT record with the certificate | issuer | client |
| `NAME.idx.ZONE` | PTR to each `HASH.cert.ZONE` holding NAME | issuer | people, monitoring |

HASH comes from the CSR's public key and its names, so the issuer and the client work it out alike, and two hosts asking for the same names with different keys get records of their own. The [record names standard](../standards/record-names.md) gives the exact rules.

## Issuing

```mermaid
sequenceDiagram
  autonumber
  actor op as Operator
  participant host as certsync client add
  participant dir as CSR folder
  participant issuer as certsync issuer
  participant ddns as Domain's DNS
  participant zone as Issuer's zone
  participant le as Let's Encrypt

  op->>host: certsync client add mail --names … --dir … --reload …
  host-->>op: HASH.csr
  op->>dir: copy HASH.csr
  issuer->>dir: read every CSR and the names it holds
  issuer->>ddns: CNAME at _acme-challenge.NAME? (authoritative)
  ddns-->>issuer: NAME.challenge.ZONE
  issuer->>zone: CERT at HASH.cert.ZONE? (authoritative)
  zone-->>issuer: none, or renewal due by ARI
  issuer->>le: order the CSR's names
  le-->>issuer: one DNS-01 challenge per name
  issuer->>zone: add TXT at NAME.challenge.ZONE
  issuer->>zone: wait until every authoritative server serves it
  issuer->>le: ready
  le->>ddns: TXT at _acme-challenge.NAME
  ddns-->>le: CNAME to NAME.challenge.ZONE
  le->>zone: TXT at NAME.challenge.ZONE
  le-->>issuer: certificate
  issuer->>zone: remove its TXT values
  issuer->>zone: CERT at HASH.cert.ZONE, PTR at NAME.idx.ZONE
```

A CSR whose names lack the CNAME, whose key is on the revocation list, or that fails another check is skipped and reported; the others go on. Each run also removes the records of certificates whose CSR is gone, so the zone itself is the issuer's state.

## Syncing

```mermaid
sequenceDiagram
  autonumber
  participant client as certsync client
  participant res as Host resolver
  participant zone as Issuer's zone
  participant ca as CA Issuers URL
  participant svc as Services

  client->>client: HASH from the host key and the configured names
  client->>res: CERT at HASH.cert.ZONE, over TCP
  res->>zone: query
  zone-->>res: certificate
  res-->>client: certificate
  alt the certificate passes every check and is newer
    client->>ca: fetch the intermediate
    client->>client: check key, names, validity and chain
    client->>client: write a new release, switch with one rename
    client->>svc: run each reload command
  else nothing installed and nothing in DNS
    client->>client: install a stand-in signed by the stand-in CA
  else anything else
    client->>client: change nothing, report it
  end
```

The stand-in lets services start on a new host before the issuer has published the real certificate. The client makes its stand-in CA on the first run and reuses it after that, and never puts a stand-in over a real certificate.

## Not part of certsync

- **A host's own name and IP addresses.** These lead to that host alone, so an ordinary ACME client on the host gets them with HTTP-01.
- **Web server and service config.** The client only places files and runs the reload commands.
- **Carrying CSRs to the issuer.** How a file reaches the folder is up to you.
- **The domains' zones.** DNSControl publishes their records, the challenge CNAMEs among them.
- **Where the issuer and clients run.** certsync ships packages and a container image; deployment is up to you.

## Decisions behind this

The [ADRs](../decisions/) record why each part works this way.
