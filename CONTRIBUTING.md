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

Labels hold each issue's kind, complexity, impact and state. Only a maintainer or the project's bot may set a `status/` label or `design/approved`; the maintainer may also have an agent set one, with a command that names the label and the issue. The [issue fields standard](docs/standards/issue-fields.md) has the full list and the allowed moves.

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

1. **One task, one branch, one pull request.** Tasks share a change only when they cannot work apart. To work on several branches at once, give each its own git worktree in the `.worktrees/` folder at the repository's root, which git ignores.
2. **Open it as a draft** and link the issue it closes. Mark it ready only when every known finding is fixed or recorded as a follow-up.
3. **Tests first.** Turn the acceptance criteria about behaviour into a list of tests, then work through it one failing test at a time ([DOD-4](docs/standards/definition-of-done.md#rules)).
4. **Keep it small** ([DOD-8](docs/standards/definition-of-done.md#rules)). A change that grows too big is split into stacked pull requests, one concern each, merged in order; each passes the check on its own, and mentions or links a file only once a part before it, or itself, adds that file.
5. **Commit** with [Conventional Commits](docs/standards/commits.md).
6. **Say what you could not verify** in the pull request template's section for it ([DOD-9](docs/standards/definition-of-done.md#rules)).
7. **Run `make check`** until it passes. CI runs the same command.
8. **Get it reviewed.** An agent first asks a fresh agent, one that hasn't seen the work, for an independent review, then Copilot. It fixes or answers every finding and asks again until nothing that blocks or should be fixed is left; then the maintainer reviews.

A change merges once its review passes and the check is green, and only the maintainer merges it, or has an agent merge it with a command that names the pull request ([AGENTS.md](AGENTS.md#rules-for-agents)). For a change with low complexity and low impact, the maintainer may turn on auto-merge instead of waiting, once the last commit is pushed and once an admin allows auto-merge under Settings → General. GitHub turns auto-merge off only for a push from someone without write access, and agents push from the maintainer's account, so an agent never pushes while it is on, and never merges or turns it on, unless the maintainer commands that action.

Review comments use [Conventional Comments](https://conventionalcomments.org/): an `issue` blocks, and a `question` blocks until it is answered. Suggestions, nitpicks and notes don't block.

Each finding is answered on its thread with the fix, naming the commit by its title, since rebasing changes the hashes; the thread is then resolved. A finding that needs a decision goes to the maintainer, one at a time and with a recommendation, and the decision is recorded where decisions live: on the RFC it changes, or in a new one.

## The check command

```sh
make check
```

It runs gofmt, go vet, staticcheck, govulncheck, the tests, a licence check on every dependency, a Markdown lint, a link check, a check that every copy of a diagram matches its source, and a test that gofmt and the Markdown lint leave out the worktrees in `.worktrees/`. The tests run twice: with the race detector, and as certsync ships, without cgo. You need Go 1.27 or later, a C compiler such as gcc for the race detector, and Node.js; the tools themselves are fetched at pinned versions.

## Branch protection

Under its ruleset, `main` takes changes only through pull requests that pass `check` against the latest `main` and have every conversation resolved, and merge by squash or rebase. No approval is required while agents push from the maintainer's own account, since GitHub lets nobody approve their own pull request; merging, or commanding an agent to merge, is the maintainer's act instead. A squash merge must take the pull request's title and description as its commit message, so an agent's trailers at the end of the description reach `main` ([COM-11](docs/standards/commits.md#merging)); an admin sets that under Settings → General → Pull Requests. The rules live in [.github/rulesets/main.json](.github/rulesets/main.json). The file does nothing by itself: an admin imports it under Settings → Rules → Rulesets, and imports it again after every change to it.

## Definition of done

A task is done when it meets its own acceptance criteria and the [definition of done](docs/standards/definition-of-done.md), which is the same for every task.

## Security

Never report a vulnerability in a public issue. See [SECURITY.md](SECURITY.md). Changes are reviewed against the [security review standard](docs/standards/security-review.md).

## Conduct

Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md).
