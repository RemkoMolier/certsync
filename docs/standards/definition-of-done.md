---
status: active
applies-to: ["**/*"]
decided-in: the initial design, before the RFC process (see the README); DOD-17 from https://github.com/RemkoMolier/certsync/issues/56
---

# Definition of done

## Scope

What every task must meet before it is done, on top of its own acceptance criteria. Acceptance criteria differ per issue; this list is the same for all of them.

## Rules

- **DOD-1.** Every acceptance criterion about behaviour MUST be covered by at least one test. A criterion about docs or settings MUST be checked in review instead, and the pull request MUST say so. Anything not covered either way MUST be named as not verified in the pull request.
- **DOD-2.** `make check` MUST pass, locally and in CI. A check that didn't run, for example because its tool is missing, counts as failed.
- **DOD-3.** Tests MUST mock only at the edges, such as the network, the clock, the file system or an outside server, and MUST NOT mock the code under test. Prefer the test lab's real servers over mocks.
- **DOD-4.** Each failing test MUST be committed before the code that makes it pass. A later change to that test MUST be explained in the pull request. The pull request's own commits, which GitHub keeps after a squash merge, are the evidence of the order.
- **DOD-5.** Docs MUST change with the behaviour they describe: reference, how-to, README, and runbooks for any new alert.
- **DOD-6.** Every new source file MUST carry the SPDX header from [Licence headers](#licence-headers).
- **DOD-7.** The change MUST be reviewed against this list and the issue, and MUST pass the [security review](security-review.md).
- **DOD-8.** The change SHOULD be about 100 changed lines, and MUST be split or agreed with a maintainer first when it nears 1,000.
- **DOD-9.** The pull request MUST say which criteria or rules it could not verify, or that it verified all of them.
- **DOD-16.** Docs MUST describe what exists. Anything not there yet is written as planned, in the future tense, and no doc promises more than holds, such as a guarantee that holds on the authoritative DNS servers but not through caches.
- **DOD-17.** Every normative rule MUST be enforced by an automated check where a reliable, proportionate one exists. Where none does, its standard MUST name the tests or the review that check it.

### Design principles

A reviewer judges these; no check can.

- **DOD-10.** Build nothing for a future that may not come (YAGNI).
- **DOD-11.** Use the simplest design that works (KISS).
- **DOD-12.** Keep one place for each piece of knowledge (DRY). Where this pulls against DOD-14, the change stays small, and the duplication found outside it becomes a new task.
- **DOD-13.** Think before coding: state assumptions, name the trade-offs, and ask on the issue when unclear.
- **DOD-14.** Change only what the task needs.
- **DOD-15.** Work towards checks that can be verified, usually tests first, and loop until they pass.

## Licence headers

Every Go file and script starts with:

```go
// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0
```

Use the comment syntax of the file's language. Markdown and config files are covered by [REUSE.toml](../../REUSE.toml) instead.

## Rationale

The same list for every task means nobody has to guess what "done" means, and reviewers know where to look. Tests first keep the acceptance criteria honest: a test that never failed proves nothing. A rule a function checks holds without anyone having to remember it, and naming the check for the rest tells a reviewer where to look.

## Checks

- DOD-2 runs in CI on every pull request, and branch protection requires it.
- DOD-9 is a section of the pull request template.
- The reviewer judges the rest.

## References

- [CONTRIBUTING.md](../../CONTRIBUTING.md), for how a change is made.
- [RFC #56](https://github.com/RemkoMolier/certsync/issues/56), for DOD-17.
- [Canon TDD](https://tidyfirst.substack.com/p/canon-tdd), for the test list and Red, Green, Refactor.
- [Small CLs](https://google.github.io/eng-practices/review/developer/small-cls.html), for change size.
