---
status: accepted
date: 2026-12-10
decided-in: RFC 16 in the first backlog
---

# 0008: Publish the Debian packages in a signed apt repository on GitHub Pages

## Context and problem

Hosts should install and update certsync with `apt`, but GitHub's own package registry doesn't host Debian packages. Where are the packages published?

## Decision drivers

- Everything stays on GitHub.
- Hosts verify what they install.
- No cost and no extra service.

## Options considered

1. `.deb` files on each release, plus a signed apt repository on GitHub Pages, published by the release workflow.
2. `.deb` files on releases only.
3. A hosted package service.

## Decision

Chosen: option 1. A key used only for signing the repository lives as a secret of a protected environment that only the release workflow can use. GitHub Pages sites are [limited to 1 GB, with a soft 100 GB of traffic a month](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits), so the repository keeps only recent versions; older packages stay attached to their releases.

### Consequences

- Good: `apt install certsync-client` and `apt upgrade` work, with signatures checked.
- Bad: the signing key must be guarded, extended and eventually replaced, with a runbook for each.

## Options compared

- Releases only: no `apt upgrade`, so hosts fall behind.
- Hosted service: another account and its limits, outside GitHub.
