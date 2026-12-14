---
status: active
applies-to: [".github/**", "docs/**"]
decided-in: the initial design, before the RFC process (see the README); ISS-3's agent at the maintainer's command from https://github.com/RemkoMolier/certsync/issues/73
---

# Issue fields

## Scope

What each issue holds and where: labels for the workflow fields, GitHub's own links for order and hierarchy, and the issue body for what the author writes.

## Rules

### Where fields live

- **ISS-1.** Labels MUST be the source of truth for an issue's kind, complexity, impact and state.
- **ISS-2.** Each label scope MUST hold at most one label per issue. Once triage is over, an issue MUST have one `kind/`, one `complexity/`, one `impact/` and one `status/` label; requests need no complexity or impact. An issue with no `status/` label counts as new.
- **ISS-3.** `status/` labels and `design/approved` MUST be set only by a maintainer or the project's bot, or by an agent at the maintainer's command that names the label and the issue ([AGENTS.md](../../AGENTS.md#rules-for-agents)). A planned function will remove any that someone else set.
- **ISS-4.** Parent and blocked-by MUST use GitHub's sub-issues and blocked-by links, never text in the body.
- **ISS-5.** Anything GitHub cannot store, such as a spike's appetite above the default of two hours and 25 USD, MUST go in one comment written by the bot, as a short YAML block. An issue's author cannot edit someone else's comment.
- **ISS-6.** The issue body MUST hold only what the author writes: the problem, the acceptance criteria and, where needed, the design.
- **ISS-7.** Issue templates MAY set a `kind/` label, and MUST NOT set any other.

### Labels

| Scope | Labels |
| --- | --- |
| `kind/` | `request`, `spike`, `rfc`, `epic`, `task` |
| `complexity/` | `low`, `medium`, `high` |
| `impact/` | `low`, `medium`, `high` |
| `status/` | `new`, `triage`, `needs-information`, `backlog`, `discussion`, `ready`, `in-progress`, `in-review`, `done`, `not-planned`, `duplicate` |
| approval | `design/approved` |

Complexity decides how much design an issue needs. Impact says how much breaks, and for whom, if the change goes wrong, judged by its consequences, not by the kind of file: low when a mistake is cheap and easy to undo; medium when it affects one feature; high when it affects a core component, security or many users. A standard or ADR about security or the architecture is high, though it is only text. A reviewer may raise either, never lower it.

### States

| State | Meaning | Moves on when |
| --- | --- | --- |
| new | Just raised; no `status/` label yet | Someone starts triage: triage |
| triage | Kind, complexity and impact being set | Settled: backlog, or discussion for an RFC. A request converted into other issues: done. Questions open: needs-information |
| needs-information | Waiting for the reporter's answers | Answered: triage |
| backlog | Accepted; nobody should start it yet | A maintainer schedules it and it holds what its complexity needs: ready |
| discussion | An RFC being discussed, for as long as useful | Accepted and recorded: done. Rejected: not-planned |
| ready | Holds what its complexity needs | Picked up with no open blocker: in-progress |
| in-progress | Being worked on | A task's change passes review and the check: in-review. A spike's findings are reported: done. An epic's last task is done: done |
| in-review | A task's change waits for the maintainer to merge it, or for auto-merge the maintainer turned on | Merged: done. A blocking comment: in-progress |
| done | Merged, reported, recorded or converted | Closed |
| not-planned | Rejected or won't do | Closed |
| duplicate | Covered by another issue, which it links | Closed |

- **ISS-8.** An issue MUST move only along the transitions above, except that a maintainer MAY move any open issue to duplicate or not-planned, and an epic follows ISS-10.
- **ISS-9.** Blocked is not a state: an issue with an open blocked-by link MUST NOT move to in-progress.
- **ISS-10.** An epic has no change of its own: it MUST move to in-progress once any of its tasks does, from backlog or ready, and to done when all its tasks are done.

### Content by complexity

- **ISS-11.** Every task MUST have a problem and acceptance criteria.
- **ISS-12.** A medium-complexity task MUST have a design on the issue before code is written.
- **ISS-13.** A high-complexity task MUST have a design approved with `design/approved` before it becomes ready.

### Acceptance criteria

- **ISS-14.** Acceptance criteria MUST be written in [EARS](https://en.wikipedia.org/wiki/Easy_Approach_to_Requirements_Syntax), one sentence each. Each criterion about behaviour MUST map to at least one test; one about docs or settings is checked in review instead ([DOD-1](definition-of-done.md#rules)).

| Pattern | Form |
| --- | --- |
| Always | The system shall … |
| On an event | When …, the system shall … |
| In a state | While …, the system shall … |
| Unwanted behaviour | If …, then the system shall … |
| Optional feature | Where …, the system shall … |

## Rationale

Anyone who opens an issue can edit its body, so the body cannot hold fields that decide what gets worked on. GitHub already records who added each label and link, so those are what count.

## Examples

The bot's comment, for a fact GitHub can't store:

```yaml
appetite: {time: 4h, cost: 50 USD}
```

## Checks

The labels are defined in [.github/labels.json](../../.github/labels.json) and synced by a workflow. The function that enforces ISS-2, ISS-3 and ISS-8 is planned; until then, maintainers check them in triage.

## References

- [GitHub sub-issues](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/adding-sub-issues) and [issue dependencies](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/creating-issue-dependencies)
- [Kubernetes issue triage](https://www.kubernetes.dev/docs/guide/issue-triage/), for needs-information.
- [#73](https://github.com/RemkoMolier/certsync/issues/73), for ISS-3's agent at the maintainer's command.
