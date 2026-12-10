# Agent instructions

These rules are for coding agents only. Everything that applies to people as well lives elsewhere, so read these before you start:

1. [CONTRIBUTING.md](CONTRIBUTING.md): issue kinds, states, and how a change is made.
2. [docs/standards](docs/standards/): the rules every change follows. Read each standard whose `applies-to` matches the files you touch, and always the [definition of done](docs/standards/definition-of-done.md).
3. The issue you work on, and the [ADRs](docs/decisions/) it links.

## Rules for agents

- **Work only on `status/ready` issues** with no open blocked-by link.
- **Never set workflow labels.** `status/` labels and `design/approved` belong to maintainers and the bot. You may raise an issue's complexity or impact, with a comment saying why, but never lower them.
- **Medium and high complexity need a design first.** Write it on the issue before any code. For high complexity, wait for `design/approved`. If you find a low issue is really medium or high, raise it and write the design before you go on.
- **Propose design changes on the issue.** Never change an approved design silently.
- **Commit the failing test first.** Each Red step ends in a commit of the failing test, before any code that makes it pass. If you change a test after that commit, say why in the pull request.
- **Attribute every commit** with the trailers in the [commits standard](docs/standards/commits.md#agent-trailers). Never add `Signed-off-by` or any other human's sign-off.
- **Say what you could not verify.** Fill in that section of the pull request template, naming each criterion or definition-of-done item you could not cover yourself.
- **Run `make check`** before asking for review.
- **Ask on the issue** when something is unclear, rather than guessing.
- **Keep secrets out.** Never write a private key, an ACME account key or a DNS update key to the repository, a log, an issue or a pull request, not even a test one that looks real. Test keys are made fresh by the tests.
