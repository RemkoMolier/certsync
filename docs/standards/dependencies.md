---
status: active
applies-to: ["**/*.go", "go.mod", "go.sum", "docs/standards/dependencies.md"]
decided-in: https://github.com/RemkoMolier/certsync/issues/4
---

# Dependencies

## Scope

Which libraries certsync uses, for which concern, and the evidence for each. It covers every module certsync imports outside the Go standard library, not the tools `make check` runs.

## Rules

- **DEP-1.** For each concern, certsync MUST use an existing library when one qualifies under DEP-2, rather than code of its own. Own code is for what no qualifying library covers.
- **DEP-2.** A library qualifies when:
  - its licence is permitted ([SEC-13](security-review.md#code-and-dependencies));
  - it is maintained: a release or a merged commit in the last 12 months, or a maintenance mode this standard accepts in its row;
  - it has tests;
  - its size and its own dependencies are in proportion to the job;
  - govulncheck reports nothing for it.
- **DEP-3.** Each concern MUST have one row in the table below, naming the library, the evidence, and what was rejected and why.
- **DEP-4.** A new library MUST get its row in the same change that adds it to `go.mod`. Replacing a library MUST go through an RFC.
- **DEP-5.** A row MUST be reviewed when its library's state changes: a major release, a maintenance notice, or a vulnerability.
- **DEP-6.** The Go standard library needs no row, and SHOULD be used where it covers the concern.

## Libraries

Evidence as of 10 December 2026, from each library's latest release and its default branch. Sizes count non-test Go lines in the package certsync uses.

| Concern | Library | Evidence | Rejected |
| --- | --- | --- | --- |
| Writing records to the issuer's zone, through as many DNS providers as possible | [libdns](https://github.com/libdns/libdns) v1.1.1, with its [rfc2136](https://github.com/libdns/rfc2136) module v1.0.1 first | MIT. libdns: 1,294 lines, no dependencies, released August 2025. rfc2136: 264 lines, 2 test files, needs libdns and miekg/dns, released May 2025. Both are active: commits up to June 2026 in libdns and November 2026 in rfc2136. One interface for every provider module; [spike #17](https://github.com/RemkoMolier/certsync/issues/17) ran rfc2136 v1.0.1 against Knot and BIND: CERT, PTR and TXT records write and read back byte for byte, and `SetRecords` replaces a record set in one update. By its source, Cloudflare's module needs an upstream change for CERT. | Own RFC 2136 code: every other provider would then be certsync's to write and test. |
| ACME, with ARI renewal | [acmez](https://github.com/mholt/acmez) v3.1.7 | Apache-2.0. 2,691 lines in its `acme` package, 4,686 in all; 10 test files, including runs against Pebble. Needs golang.org/x/crypto and golang.org/x/net; Pebble and its other requirements are for its tests only. Supports ARI and the `replaces` field that makes a renewal exempt from rate limits. Released September 2026. | [golang.org/x/crypto/acme](https://pkg.go.dev/golang.org/x/crypto/acme) v0.61.0: BSD-3-Clause and 2,630 lines, but no ARI and no `replaces` field, so certsync would write both. [lego](https://github.com/go-acme/lego) v5.10.0: 98 direct and 123 indirect requirements, and its 253 DNS providers write only challenge TXT records, not CERT or PTR. |
| DNS queries: CNAME checks, authoritative lookups, CERT over TCP | [miekg/dns](https://github.com/miekg/dns) v1.1.74 | BSD-3-Clause. 22,220 lines, 38 test files, needs golang.org/x/net, x/sync and x/sys. Already required by the rfc2136 module. Released December 2026, but its README says v1 now gets only specific fixes and will be archived, and v2 lives at [codeberg.org/miekg/dns](https://codeberg.org/miekg/dns). Accepted in maintenance mode while rfc2136 depends on v1; review when it moves. | `net.Resolver` in the standard library: no CERT lookups, and no control over TCP or which server to ask. |
| Configuration: one file in JSON, YAML or TOML, overridden by `CERTSYNC_` environment variables | [koanf](https://github.com/knadh/koanf) v2.4.1, with its json, yaml and toml parsers and its env and fs providers | MIT. Core: 1,455 lines, 7 test files, 3 direct and 1 indirect requirements, released October 2026. Each parser is 28 to 43 lines; YAML needs go.yaml.in/yaml/v3, TOML needs pelletier/go-toml/v2. The env provider is 114 lines; the fs provider, 41 lines, reads through `io/fs` as the CSR folder does, and is tested in koanf's `tests/fs_test.go`. Each module is separate, so only the formats and sources used come in. Chosen in [RFC #5](https://github.com/RemkoMolier/certsync/issues/5). | [viper](https://github.com/spf13/viper) v1.21.0: 10 direct and 7 indirect requirements, every format always included. Own code reading JSON with `$` values: own code where a library qualifies, and JSON only. |
| Writing the metrics file in the Prometheus text format | [VictoriaMetrics/metrics](https://github.com/VictoriaMetrics/metrics) v1.45.0 | MIT. 4,477 lines, 23 test files, needs valyala/histogram and golang.org/x/sys, plus valyala/fastrand indirectly. Released November 2026. `Set.WritePrometheus` writes a set of metrics to any writer, so to a temporary file that is then renamed. With `metrics.ExposeMetadata(true)` it writes `# HELP` and `# TYPE` lines; its HELP line holds only the metric's name. Chosen in [RFC #7](https://github.com/RemkoMolier/certsync/issues/7). | [prometheus/client_golang](https://github.com/prometheus/client_golang) v1.25.0: Apache-2.0, but 12 direct and 11 indirect requirements, protobuf among them, out of proportion for a handful of gauges. Own code: a library qualifies. |
| Watching the CSR folder | [fsnotify](https://github.com/fsnotify/fsnotify) v1.10.1 | BSD-3-Clause. 3,130 lines, 6 test files, needs golang.org/x/sys. Released May 2026. | Polling only: acts up to a run interval late, against [ADR 0008](../decisions/0008-run-once-or-as-daemon.md)'s pickup within a minute. Note that fsnotify doesn't see writes made from other machines on NFS or SMB shares; there, the periodic run picks them up. |

## Rationale

Every line certsync doesn't write is a line it doesn't have to test or keep up, and a library that serves many projects gets more eyes than certsync's own code would. The limits in DEP-2 keep that trade honest: a small concern shouldn't pull in a large tree, and an unmaintained library is code certsync would end up owning anyway.

## Checks

- SEC-13's licence check and govulncheck run in `make check`.
- The reviewer checks DEP-3 and DEP-4 when `go.mod` changes. A function that fails when a direct requirement in `go.mod` has no row here is planned.

## References

- [RFC #4](https://github.com/RemkoMolier/certsync/issues/4), which set this standard; [RFC #5](https://github.com/RemkoMolier/certsync/issues/5), which added koanf, and [RFC #7](https://github.com/RemkoMolier/certsync/issues/7), which added VictoriaMetrics/metrics.
- [ADR 0002](../decisions/0002-single-issuer-zone.md): the issuer writes to one zone.
- [Security review](security-review.md)
