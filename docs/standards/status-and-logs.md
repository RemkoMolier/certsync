---
status: active
applies-to: ["cmd/**", "internal/**", "contrib/prometheus/**"]
decided-in: https://github.com/RemkoMolier/certsync/issues/7
---

# Status and logs

## Scope

How the issuer and the client expose their status: the metrics file, the logs, and systemd's status line. Which alerts to raise is the operator's choice; the example rules in `contrib/prometheus/` follow these names.

## Rules

### Metrics

- **STS-1.** Each daemon MUST write its metrics in the [Prometheus text exposition format](https://prometheus.io/docs/instrumenting/exposition_formats/) to one file, at a path set in its config, for [node_exporter's textfile collector](https://github.com/prometheus/node_exporter#textfile-collector) or anything else that reads that format.
- **STS-2.** It MUST write the file after every run, atomically: to a temporary file in the same folder, then renamed over the old one.
- **STS-3.** Metric names MUST start with `certsync_`, use base units, and follow Prometheus' [naming conventions](https://prometheus.io/docs/practices/naming/), such as `_seconds` and `_timestamp_seconds`. Every metric MUST have `# HELP` and `# TYPE` lines.
- **STS-4.** Labels MUST have a bounded set of values, such as `role` and `certificate`, and MUST NOT hold secrets (SEC-1).
- **STS-5.** At least these metrics MUST be written:

  | Metric | Written by | Meaning |
  | --- | --- | --- |
  | `certsync_last_run_timestamp_seconds` | both | when the last run ended |
  | `certsync_last_success_timestamp_seconds` | both | when the last run ended without errors |
  | `certsync_certificate_expiry_timestamp_seconds{certificate}` | both | when the installed or published certificate expires |
  | `certsync_certificate_stand_in{certificate}` | client | 1 while a stand-in is installed, else 0 |
  | `certsync_csrs_skipped` | issuer | CSRs skipped in the last run |

### Logs

- **STS-6.** Logs MUST be JSON lines on standard error, written with Go's `log/slog`, each with `time`, `level` and `msg`, and with `certificate`, `name` or `hash` where they apply.
- **STS-7.** Logs MUST NOT contain secrets (SEC-1), and MUST NOT repeat a certificate's contents.

### systemd and exit status

- **STS-8.** Under systemd, a daemon SHOULD set a one-line `STATUS=` after each run, through sd_notify, so `systemctl status` shows it.
- **STS-9.** A single run MUST exit with 0 only when everything it tried succeeded.

## Rationale

The Prometheus text format is what most monitoring already reads, and a file needs nothing to listen ([SEC-17](security-review.md#network)). JSON lines are parsed by journald, Loki and every log shipper. Stable names and bounded labels keep alert rules simple and cheap.

## Examples

```text
# HELP certsync_certificate_expiry_timestamp_seconds When the installed certificate expires.
# TYPE certsync_certificate_expiry_timestamp_seconds gauge
certsync_certificate_expiry_timestamp_seconds{certificate="mail"} 1.7987e+09
```

## Checks

The tests parse the metrics file with a Prometheus text parser and check the names in STS-5. The reviewer judges the rest.

## References

- [RFC #7](https://github.com/RemkoMolier/certsync/issues/7), which set this standard.
- [ADR 0007](../decisions/0007-status-as-metrics-and-logs.md)
