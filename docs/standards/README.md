# Standards

The rules every change follows, one short file per topic. Each starts with front matter saying where it applies, so people, agents and checks know when to read it. Start a new one from the [template](template.md).

A standard is proposed as an RFC issue. Once accepted, it lands here, and wherever a function can check a rule, `make check` or CI does.

An ADR or standard settled with the maintainer in the initial design, before this repository and its RFC issues existed, says so in its `decided-in`, or names the RFC of the first backlog it came from; later ones name their RFC issue.
