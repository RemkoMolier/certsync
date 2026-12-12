# Contributing to certsync

Thank you for helping. This page explains how work is captured, how a change gets merged, and the one command that tells you whether a change is ready. The rules themselves live in [docs/standards](docs/standards/), so people and agents read the same text.

## Start with an issue

Every pull request needs an issue that states the problem it solves. Pick the kind of issue that fits:

| Kind | Use it for | Ends in |
| --- | --- | --- |
| Request | A question or remark, in your own words | Triage turns it into other issues, links them, and closes it |
| Spike | An open question to investigate, time-boxed | Findings, and the RFCs, epics or tasks they call for |
| RFC | A decision or a standard to agree on | An ADR in `docs/decisions`, a standard in `docs/standards`, or both |
| Epic | A goal too big for one change | Done when all its tasks are done |
| Task | One concern, small enough for one change | A merged pull request |

If you are not sure, open a request. Nobody implements a request directly. Dependabot's update pull requests are the one exception to "an issue first".

A task is small enough when it covers one concern, fits in one change, can be reviewed in one sitting, and has acceptance criteria that can be written as tests before any code exists, or, for docs and settings, checked in review. Acceptance criteria use [EARS](docs/standards/issue-fields.md#acceptance-criteria).

## How an issue moves

Labels hold each issue's kind, complexity, impact and state. Only a maintainer or the project's bot may set a `status/` label or `design/approved`. The [issue fields standard](docs/standards/issue-fields.md) has the full list and the allowed moves.

```text
new → triage → backlog → ready → in-progress → in-review → done
      triage → discussion (RFCs) → done or not-planned
      triage → needs-information → triage
```

A converted request goes from triage straight to done, a spike from in-progress to done once it reports, an epic to done when its last task is, and a maintainer can close any open issue as duplicate or not-planned.

- **Low complexity** needs a problem and acceptance criteria.
- **Medium complexity** also needs a design, written on the issue before any code.
- **High complexity** needs that design approved by a maintainer, shown by the `design/approved` label, before the issue becomes ready.

Only `status/ready` issues are picked up. Blocked is not a state: an issue with an open blocked-by link stays where it is.

## How a change is made

1. **One task, one branch, one pull request.** Tasks share a change only when they cannot work apart.
2. **Open it as a draft** and link the issue it closes.
3. **Tests first.** Turn the acceptance criteria about behaviour into a list of tests, then work through it one failing test at a time ([DOD-4](docs/standards/definition-of-done.md#rules)).
4. **Keep it small** ([DOD-8](docs/standards/definition-of-done.md#rules)).
5. **Commit** with [Conventional Commits](docs/standards/commits.md).
6. **Say what you could not verify** in the pull request template's section for it ([DOD-9](docs/standards/definition-of-done.md#rules)).
7. **Run `make check`** until it passes. CI runs the same command.

A change merges once its review passes and the check is green, and only the maintainer merges it. For a change with low complexity and low impact, the maintainer may turn on auto-merge instead of waiting; agents never merge or turn on auto-merge.

Review comments use [Conventional Comments](https://conventionalcomments.org/): an `issue` blocks, and a `question` blocks until it is answered. Suggestions, nitpicks and notes don't block.

## The check command

```sh
make check
```

It runs gofmt, go vet, staticcheck, govulncheck, the tests, a licence check on every dependency, a Markdown lint and a link check. You need Go 1.27 or later and Node.js; the tools themselves are fetched at pinned versions.

## Branch protection

`main` takes changes only through pull requests that pass `check` against the latest `main` and have every conversation resolved, and merge by squash or rebase. No approval is required while agents push from the maintainer's own account, since GitHub lets nobody approve their own pull request; merging is the maintainer's act instead. A squash merge takes the pull request's title and description as its commit message, so an agent's trailers at the end of the description reach `main` ([COM-11](docs/standards/commits.md#merging)); an admin sets that under Settings → General → Pull Requests. The rules live in [.github/rulesets/main.json](.github/rulesets/main.json). The file does nothing by itself: an admin imports it under Settings → Rules → Rulesets, and imports it again after every change to it.

## Definition of done

A task is done when it meets its own acceptance criteria and the [definition of done](docs/standards/definition-of-done.md), which is the same for every task.

## Security

Never report a vulnerability in a public issue. See [SECURITY.md](SECURITY.md). Changes are reviewed against the [security review standard](docs/standards/security-review.md).

## Conduct

Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md).
