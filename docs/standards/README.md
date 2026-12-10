# Standards

The rules every change follows, one short file per topic. Each starts with front matter saying where it applies, so people, agents and checks know when to read it. Start a new one from the [template](template.md).

A standard is proposed as an RFC issue. Once accepted, it lands here, and wherever a function can check a rule, `make check` or CI does.

| Standard | Applies to |
| --- | --- |
| [Definition of done](definition-of-done.md) | every change |
| [Commits](commits.md) | every commit |
| [Issue fields](issue-fields.md) | issues, labels and templates |
| [Security review](security-review.md) | every change |
| [Record names and the hash input](record-names.md) | code that names records |
| [Dependencies](dependencies.md) | every library certsync uses, and `go.mod` |
| [Releases](releases.md) | what every release ships, and where |
| [Status and logs](status-and-logs.md) | the metrics file, the logs and the exit status |
