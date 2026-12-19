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

## Context

```mermaid
flowchart TB
  operator["Operator<br/>[Person]<br/>manages the domains' DNS,<br/>carries CSRs, answers alerts"]
  certsync["certsync<br/>[Software system]<br/>gets certificates and<br/>installs them on edge hosts"]
  le["Let's Encrypt<br/>[External system]<br/>ACME certificate authority"]
  zonedns[("Issuer's zone<br/>[External system]<br/>authoritative DNS, RFC 2136 updates")]
  domaindns[("Domains' DNS<br/>[External system]<br/>managed by their owner,<br/>for example with DNSControl")]
  services["Services on edge hosts<br/>[External system]<br/>Postfix, nginx and others"]
  monitoring["Monitoring<br/>[External system]<br/>node_exporter and alert rules"]

  operator -- "adds certificates,<br/>carries CSRs" --> certsync
  operator -- "publishes CNAMEs and CAA" --> domaindns
  certsync -- "orders and renews" --> le
  certsync -- "writes TXT, CERT, PTR;<br/>reads certificates" --> zonedns
  le -- "follows the CNAME<br/>to check challenges" --> domaindns
  certsync -- "installs files,<br/>runs reload commands" --> services
  monitoring -- "reads metrics files" --> certsync
```

## Containers

```mermaid
flowchart TB
  subgraph home["At home"]
    issuer["certsync issuer<br/>[Go binary]<br/>reads CSRs, orders, publishes"]
    csrdir[("CSR folder<br/>[files]<br/>one CSR per certificate")]
    revoked[("revoked folder<br/>[files]<br/>revoked keys")]
    record[("issuance record<br/>[files]<br/>every certificate and chain it got")]
    keys[("account key, DNS update key<br/>[files, CERTSYNC_ environment]")]
  end
  subgraph edge["Each edge host"]
    client["certsync client<br/>[Go binary]<br/>resolves, verifies, installs"]
    config[("config directory<br/>[files, root's]<br/>client.json, client.d/")]
    keydir[("key folder, such as /var/lib/certsync/<br/>[files, the client's user's]<br/>host key")]
    live[("certificate folders<br/>[files]<br/>releases, switched by rename")]
    resolver["host resolver"]
  end
  zone[("Issuer's zone<br/>[authoritative DNS]")]
  le["Let's Encrypt"]

  csrdir --> issuer
  revoked --> issuer
  issuer <--> record
  keys --> issuer
  issuer -- "ACME, DNS-01, ARI" --> le
  issuer -- "RFC 2136 with TSIG:<br/>TXT, CERT, PTR only" --> zone
  config --> client
  client <--> keydir
  client -- "CERT queries over TCP" --> resolver
  resolver --> zone
  client --> live
```

| Part | Holds | Talks to |
| --- | --- | --- |
| Issuer | the ACME account key, the zone's update key, the CSR and revoked folders, its issuance record | Let's Encrypt, the zone's primary server, the domains' authoritative servers (read only) |
| Issuer's zone | challenge TXT records, one CERT record per certificate, the CA certificates above them, the PTR indexes by key and by name | nobody; it answers queries |
| Client | the host's private key and its config | the host's resolver, local services |

The config directory is root's, so the client's user can't change what the client runs ([REL-6](../standards/releases.md#what-a-release-ships)). The host key has a folder of its own that the client's user can write, such as `/var/lib/certsync/`, inside folders that only root can write, so the client can make its key on first start. Run as root, as `certsync client add` and `certsync csr` may be, certsync makes or uses the key for the client's user ([decision on #52](https://github.com/RemkoMolier/certsync/issues/52#issuecomment-7678711051)).

Both the issuer and the client run once by default and exit, which suits cron jobs, tests and scripts. With `--daemon` they keep running: the issuer acts within a minute of a change in its CSR folder, and both run again periodically, with some jitter; the defaults are in the reference docs.

## Names in the issuer's zone

| Name | Record | Written by | Read by |
| --- | --- | --- | --- |
| `_acme-challenge.NAME`, in the domain's own zone | CNAME to `NAME.challenge.ZONE` | you, with your DNS tooling | Let's Encrypt, and the issuer's check |
| `NAME.challenge.ZONE` | TXT, only during an order | issuer | Let's Encrypt |
| `HASH.cert.ZONE` | one CERT record with the certificate | issuer | client |
| `KEYID.ca.ZONE` | one CERT record: of the CA certificates with that key identifier, the one issued latest, never a self-signed root | issuer | client |
| `NAME.idx.ZONE` | PTR to each `HASH.cert.ZONE` holding NAME | issuer | people, monitoring |
| `KEYHASH.key.ZONE` | PTR to each `HASH.cert.ZONE` for that key | issuer | people, monitoring |

HASH comes from the CSR's public key and its names, so the issuer and the client work it out alike, and two hosts asking for the same names with different keys get records of their own. The [record names standard](../standards/record-names.md) gives the exact rules.

## Issuing

```mermaid
sequenceDiagram
  autonumber
  actor op as Operator
  participant host as certsync client add
  participant dir as CSR folder
  participant issuer as certsync issuer
  participant rec as Issuance record
  participant ddns as Domain's DNS
  participant zone as Issuer's zone
  participant le as Let's Encrypt

  op->>host: certsync client add mail --names … --dir … --reload …
  host-->>op: HASH.csr
  op->>dir: copy HASH.csr
  issuer->>dir: read the whole folder, and check each CSR's signature, key and names
  opt the record keeps an order from an earlier run
    issuer->>le: fetch its certificate once issued, finalise it only while its CSR is in the folder and its key isn't revoked, and drop it only if it was never finalised
    le-->>issuer: its certificate, if it was issued
  end
  issuer->>ddns: CNAME at _acme-challenge.NAME? (authoritative)
  ddns-->>issuer: NAME.challenge.ZONE
  issuer->>rec: newest certificate for this CSR?
  rec-->>issuer: none, or one with its chain
  opt it holds one
    issuer->>le: renewal window for that certificate (ARI)
    le-->>issuer: renew now, or later
  end
  issuer->>le: order the CSR's names, if none or due, naming the one a renewal replaces, or not if refused as already replaced
  le-->>issuer: the order, with one DNS-01 challenge per name
  issuer->>rec: keep the order's URL and its CSR's HASH, so a later run can finish it
  issuer->>zone: add TXT at NAME.challenge.ZONE
  issuer->>zone: wait until every authoritative server serves it
  issuer->>le: ready
  le->>ddns: TXT at _acme-challenge.NAME
  ddns-->>le: CNAME to NAME.challenge.ZONE
  le->>zone: TXT at NAME.challenge.ZONE
  le-->>issuer: certificate
  issuer->>issuer: check it holds the CSR's key and exactly its names
  issuer->>rec: keep the certificate and its chain
  issuer->>zone: remove its TXT values
  issuer->>zone: CERT at KEYID.ca.ZONE for each CA certificate in its chain, from the root down, except a self-signed root
  issuer->>zone: last, the leaf: CERT at HASH.cert.ZONE, PTRs at NAME.idx.ZONE and KEYHASH.key.ZONE
  issuer->>zone: walk every published chain on the authoritative servers, finish a half-done CA replacement, and publish again from the record a chain that doesn't verify, or the newest certificate for a CSR still in the folder that isn't published, unless its key is revoked or a later one is published
```

A CSR whose names lack the CNAME, whose key is on the revocation list, or that fails another check is skipped and reported; the others go on. Each run also removes the records of certificates whose CSR is gone, and the CA certificates that have expired or been replaced; a CA certificate that no chain reaches any more stays until it expires. Besides the zone, the issuer keeps an issuance record: every certificate and chain it got, kept until each expires, and each order with its CSR's HASH until it is finished, from which it publishes ([ADR 0005](../decisions/0005-csr-folder-as-database.md)). It retires certificates only after reading the whole folder without error, and none from a folder that is missing, unreadable or empty ([SEC-9](../standards/security-review.md#what-certsync-may-write)). Since CA records are shared, it also walks every published chain each run, and repairs one a failure broke by publishing again from its issuance record, never by ordering ([RN-13](../standards/record-names.md#ca-certificates)).

## Syncing

```mermaid
sequenceDiagram
  autonumber
  participant client as certsync client
  participant res as Host resolver
  participant zone as Issuer's zone
  participant svc as Services

  client->>client: HASH from the host key and the configured names
  client->>res: CERT at HASH.cert.ZONE, over TCP
  res->>zone: query
  zone-->>res: answer
  res-->>client: answer
  client->>client: check key, exact names, validity, and that it is a TLS server certificate
  opt it passes, and nothing usable is in place, the live one is a stand-in, or it is the live one or issued later
    loop up to four CA certificates, until a name holds no record
      client->>res: CERT at KEYID.ca.ZONE over TCP, KEYID from the Authority Key Identifier
      res-->>client: answer, through the issuer's zone
    end
    client->>client: verify the chain for server authentication against the roots the host trusts
  end
  alt every check passed, the chain included, and it isn't the live one, unless its chain verifies where the installed one doesn't, or is longer
    client->>client: write a new release, the leaf with every CA certificate followed, record a pending reload, and switch with one rename
  else nothing usable in place, no valid certificate in DNS, stand-ins on
    client->>client: write a self-signed stand-in as a new release, record a pending reload, and switch with one rename
  else otherwise
    client->>client: change nothing, report any failed check
  end
  opt a daemon that hasn't sent READY=1 yet
    client->>client: send READY=1, if it may now (STS-10)
  end
  opt a reload is pending, from this run or an earlier one, and READY=1 isn't being held back
    client->>svc: run each reload command
    client->>client: clear the pending reload once every one succeeded
  end
```

The client gets the CA certificates from the issuer's zone too, following each certificate's Authority Key Identifier through at most four of them, and makes no other network request ([SEC-6 and SEC-7](../standards/security-review.md#what-certsync-may-write), [RN-15](../standards/record-names.md#ca-certificates)). It installs every CA certificate it followed, so each host serves the whole chain from the zone, and accepts it only if it verifies against the roots the host already trusts. Each key identifier holds one record, so the client never chooses, and a failed lookup or a refused answer installs nothing from DNS: where nothing usable is in place, it counts as no valid certificate, so the stand-in goes in unless stand-ins are off. Through resolver caches the zone is only eventually consistent: a client may meet an older CA record, whose chain it keeps until its next certificate or until that chain stops verifying, or a cached "no such name", which leaves a chain cut short: installed if it still verifies, and repaired once DNS shows a longer one that does, or one that verifies where it doesn't. A forged CA certificate fails the chain check; the [security model](security-model.md) explains.

The stand-in lets services start where no usable certificate is in place: on a new host before the issuer has published the real certificate, or once the installed one is no longer usable, because it expired, no longer matches the config or isn't a TLS server certificate. Stand-ins are on by default and can be turned off ([ADR 0009](../decisions/0009-stand-in-until-the-real-certificate.md)). A stand-in is self-signed with the host's own key. A stand-in goes only where no usable certificate is in place, never over a usable real one, and any valid certificate from DNS replaces it.

## Not part of certsync

- **A host's own name and IP addresses.** These lead to that host alone, so an ordinary ACME client on the host gets them with HTTP-01. Such names need a CAA record of their own that allows HTTP-01, or one on a closer parent, since a strict record higher up would refuse them ([ADR 0002](../decisions/0002-single-issuer-zone.md)).
- **Web server and service config.** The client only places files and runs the reload commands. The metrics describe the files in place, not what a service has loaded; until a reload succeeds, `certsync_reload_pending` says a service may still hold the previous certificate.
- **Carrying CSRs to the issuer.** How a file reaches the folder is up to you.
- **The domains' zones.** You publish their records with your own DNS tooling, the challenge CNAMEs and CAA records among them; the issuer only checks the CNAMEs. The [how-to guides](../how-to/) will show a DNSControl example ([ADR 0002](../decisions/0002-single-issuer-zone.md)).
- **Where the issuer and clients run.** certsync will ship packages and a container image; deployment is up to you.

## Decisions behind this

The [ADRs](../decisions/) record why each part works this way.
