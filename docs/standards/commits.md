---
status: active
applies-to: ["**/*"]
decided-in: the initial design, before the RFC process (see the README)
---

# Commits

## Scope

How commit messages are written, for people and agents alike, and the trailers agents add.

## Rules

- **COM-1.** Every commit message MUST follow [Conventional Commits 1.0](https://www.conventionalcommits.org/en/v1.0.0/): `type(scope): summary`, where the scope is optional.
- **COM-2.** The type MUST be one of `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `build`, `ci` or `chore`.
- **COM-3.** A breaking change MUST say so with `!` after the type or scope, and with a `BREAKING CHANGE:` footer.
- **COM-4.** The summary MUST be in the imperative, start with a lower-case letter, and end without a full stop, and SHOULD stay under 72 characters. Names such as `AGENTS.md` or `CI` keep their case.
- **COM-5.** The body SHOULD say why the change is made; the diff already shows what.
- **COM-6.** A commit MUST NOT contain secrets, generated binaries or unrelated changes.
- **COM-7.** A Red commit, holding only a failing test, SHOULD use the type `test` and say which criterion it covers.

### Agent trailers

- **COM-8.** Every commit an agent makes MUST end with these two trailers, naming the agent and model, and the session that made it:

  ```text
  Assisted-by: AGENT/MODEL
  Agent-Session: SESSION-ID-OR-LINK
  ```

  For example, `Assisted-by: claude-code/claude-opus-5-5`.

- **COM-9.** An agent MUST NOT add `Signed-off-by` or any other human's sign-off. Only a person can certify their own contribution.

### Merging

- **COM-10.** A pull request MUST merge by squash or rebase, never with a merge commit, so that every commit on `main` follows these rules. Each commit SHOULD pass `make check` on its own, since a rebase merge puts every one on `main`. A pull request's title MUST follow COM-1 to COM-4, since a squash merge turns it into the commit's summary.
- **COM-11.** An agent's pull request description MUST end with the trailers of COM-8, apart from a footer the agent's tooling adds below them. The repository MUST be set to squash with the pull request's title and description as the commit message, so the trailers reach `main` once, at the end. Where an agent's tooling adds a footer below them, the maintainer MAY remove it in the squash dialog. Git reads trailers only from a message's last paragraph, so left in, the footer turns them into plain text, which a search such as `git log --grep=Assisted-by` still finds.

## Rationale

Conventional Commits let the changelog and the version bump come from the history. The trailers let anyone trace a change back to the conversation that made it.

## Examples

Good:

```text
feat(client): install a stand-in certificate on first start

A service that needs its certificate to start would otherwise fail on
a new host until the issuer has published the real one.
```

Bad: `Fixed stuff.` It has no type, says nothing, and ends with a full stop.

## Checks

The reviewer checks these rules for now. A function that checks the commit format and the agent trailers on every pull request is planned.

## References

- [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
- [The Linux kernel's rules for coding assistants](https://docs.kernel.org/process/coding-assistants.html), on sign-offs.
