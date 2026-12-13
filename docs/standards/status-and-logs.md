---
status: active
applies-to: ["cmd/**", "internal/**", "contrib/prometheus/**"]
decided-in: https://github.com/RemkoMolier/certsync/issues/7; STS-9's --no-missing and STS-10 from https://github.com/RemkoMolier/certsync/issues/2; STS-5's kept timestamps and reload metric, and STS-10's failed writes, from the maintainer's review of https://github.com/RemkoMolier/certsync/pull/13
---

# Status and logs

## Scope

How the issuer and the client expose their status: the metrics file, the logs, and systemd's status line and ready signal. Which alerts to raise is the operator's choice; the example rules planned for `contrib/prometheus/` will follow these names.

## Rules

### Metrics

- **STS-1.** The issuer and the client MUST each write their metrics in the [Prometheus text exposition format](https://prometheus.io/docs/instrumenting/exposition_formats/) to a file of its own, at a path set in its config, by default `certsync-issuer.prom` and `certsync-client.prom`, for [node_exporter's textfile collector](https://github.com/prometheus/node_exporter#textfile-collector) or anything else that reads that format.
- **STS-2.** Each MUST write the file at the end of every run, as a single run or as a daemon, atomically: to a temporary file in the same folder, then renamed over the old one. When that fails, a single run exits non-zero (STS-9); a daemon MUST log an error and try again at the end of its next run. Monitoring can see a file that stopped changing by `certsync_last_run_timestamp_seconds`, or by node_exporter's `node_textfile_mtime_seconds`.
- **STS-3.** Metric names MUST start with `certsync_`, use base units, and follow Prometheus' [naming conventions](https://prometheus.io/docs/practices/naming/), such as `_seconds` and `_timestamp_seconds`. Every metric MUST have `# TYPE` and `# HELP` lines; the HELP line MAY hold only the metric's name.
- **STS-4.** Every metric MUST carry a `role` label, `issuer` or `client`, so queries can tell them apart when both run on one host. The two MUST NOT write the same file, since each rewrites the whole file. Labels MUST have a bounded set of values, such as `role` and `certificate`, and MUST NOT hold secrets (SEC-1).
- **STS-5.** At least these metrics MUST be written:

  | Metric | Written by | Meaning |
  | --- | --- | --- |
  | `certsync_last_run_timestamp_seconds{role}` | both | when the last run ended |
  | `certsync_last_success_timestamp_seconds{role}` | both | when the last run ended without errors |
  | `certsync_certificate_expiry_timestamp_seconds{role,certificate}` | both | when the installed or published certificate expires |
  | `certsync_certificate_stand_in{role,certificate}` | client | 1 while a stand-in is installed, else 0 |
  | `certsync_certificate_installed{role,certificate}` | client | 1 while a certificate file is in place, a stand-in included, else 0 |
  | `certsync_certificate_usable{role,certificate}` | client | 1 while the certificate in place is usable (SEC-8), a stand-in included, else 0 |
  | `certsync_certificate_trusted{role,certificate}` | client | 1 while the certificate in place is trusted (SEC-8), else 0 |
  | `certsync_lookup_success_timestamp_seconds{role,certificate}` | client | when a lookup of the certificate and its chain last succeeded |
  | `certsync_reload_pending{role,certificate}` | client | 1 while a reload is pending after a switch, so a service may still hold the previous certificate (SEC-20), else 0 |
  | `certsync_csrs_skipped{role}` | issuer | CSRs skipped in the last run |

  The two success timestamps MUST keep their last value through runs without a newer success, so a failed single run or a restart doesn't reset them. Each role keeps them in a small state file of its own beside its metrics file, rather than parsing the metrics file back; it serves only the metrics. Until the first success, they are left out, and a certificate no longer in the config drops out of every metric.

### Logs

- **STS-6.** Logs MUST be JSON lines on standard error, written with Go's `log/slog`, each with `time`, `level` and `msg`, and with `certificate`, `name` or `hash` where they apply.
- **STS-7.** Logs MUST NOT contain secrets (SEC-1), and MUST NOT repeat a certificate's contents.

### systemd and exit status

- **STS-8.** Under systemd, a daemon SHOULD set a one-line `STATUS=` after each run, through sd_notify, so `systemctl status` shows it.
- **STS-9.** A single run of the client MUST exit with 0 unless writing a certificate, writing the metrics file or running a reload command failed, or, when started with `--no-missing`, a certificate in its config has no usable certificate in place (SEC-8), whether none is there or the one there isn't usable. A stand-in is usable. With stand-ins on, or with `--no-missing`, exit 0 therefore says that a usable certificate is in place for every certificate in the config; it never says that a renewal succeeded, which is for the metrics. Making or writing a stand-in that fails counts as writing a certificate that failed. A run that can't start, because of bad flags, a bad config or an unreadable host key, MUST exit non-zero, with 2 for a usage error. Other problems, such as a failed lookup, show in the logs and the metrics. A single run of the issuer MUST exit with 0 only when every CSR was handled, none skipped, and its metrics file was written.
- **STS-10.** As a daemon under systemd, the client MUST send `READY=1` after its first pass, unless writing a certificate failed in that pass and left a certificate in its config with nothing usable in place; it then MUST hold `READY=1` back until a pass puts a usable one there. With `--no-missing`, it MUST send it only once a usable certificate is in place for every certificate in its config. Other failures, such as a failed lookup, reload command or metrics write, don't hold it back; the client tries them again on every pass and reports them (SEC-20, STS-2). The client MUST send `READY=1`, once it may, before it runs any reload command in that pass, since a service ordered after the client waits for the client's start to finish, so a reload run first would wait on `READY=1` forever; the reloads stay pending until then. An optional setting, off by default, limits how long it holds `READY=1` back; when that runs out, the client MUST exit non-zero instead, so systemd marks it failed. While it holds `READY=1` back, it MUST send `EXTEND_TIMEOUT_USEC` at the start of each pass, the first included, each time for longer than a pass can take plus the interval and the largest jitter, so systemd's start time-out doesn't stop it.

## Rationale

The Prometheus text format is what most monitoring already reads, and a file needs nothing to listen ([SEC-17](security-review.md#network)). journald keeps each JSON line as its message, without parsing it, so `journalctl -p` can't filter on its level; Loki and the common log shippers parse the fields. Stable names and bounded labels keep alert rules simple and cheap.

Exit 0 says at most that a usable certificate is in place for every certificate in the config, so that a run with a stand-in or a failed lookup doesn't hold back the services that depend on the client. Renewal health is for monitoring, which needs at least three alerts, with thresholds of the operator's choosing: a certificate close to expiry (`certsync_certificate_expiry_timestamp_seconds`), a certificate in place that stays untrusted, such as a stand-in, for too long (`certsync_certificate_trusted`), and lookups failing for too long (`certsync_lookup_success_timestamp_seconds`). Each also has to fire when its metric is absent: a success timestamp is left out until the first success, so a lookup that never succeeded has none, and a metrics file that is stale or missing shows only through its age, `certsync_last_run_timestamp_seconds` or node_exporter's `node_textfile_mtime_seconds`, or through the series disappearing.

## Examples

```text
# HELP certsync_certificate_expiry_timestamp_seconds
# TYPE certsync_certificate_expiry_timestamp_seconds gauge
certsync_certificate_expiry_timestamp_seconds{role="client",certificate="mail"} 1.7987e+09
```

## Checks

The tests will parse the metrics file with a Prometheus text parser and check the names in STS-5. The reviewer judges the rest.

## References

- [RFC #7](https://github.com/RemkoMolier/certsync/issues/7), which set this standard, [RFC #2](https://github.com/RemkoMolier/certsync/issues/2), for STS-9's `--no-missing` and STS-10, and the maintainer's review of [#13](https://github.com/RemkoMolier/certsync/pull/13), for STS-5's kept timestamps and reload metric, and STS-10's failed writes.
- [ADR 0007](../decisions/0007-status-as-metrics-and-logs.md)
