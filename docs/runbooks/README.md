# Runbooks

What to do when an alert fires, or when a rare, risky or manual procedure is due. Every alert gets a runbook. Start a new one from the [template](template.md).

A runbook changes only when something in it turns out to be wrong or out of date. Each use is recorded as a comment on the issue or incident it served, not in the runbook.

## Planned

The alerts are examples: the repository will ship Prometheus rules for them in `contrib/prometheus/`, built on the [status and logs standard](../standards/status-and-logs.md). What to alert on is the operator's choice.

| Runbook | Trigger |
| --- | --- |
| A certificate is close to expiry and not renewed | alert |
| Issuer runs have failed for an hour | alert |
| A CSR or config was skipped | alert |
| A host's private key was stolen | situation |
| The issuer won't start | situation |
| A host waits at boot for its certificates | situation |
| The apt signing key is about to expire | situation |
