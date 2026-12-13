---
status: active
applies-to: ["**/*.go", "go.mod"]
decided-in: https://github.com/RemkoMolier/certsync/issues/56
---

# Go code

## Scope

How certsync's Go is written where idiomatic Go leaves more than one good answer: layout, errors, logging, secrets, concurrency, files, data and tests, and the Go release that builds it. What the code must do is for the other standards; where a rule here would repeat one of theirs, it links that rule instead. This is a contract for agents and people working apart, not a Go textbook: the common Go guides are its baseline, by link (GO-2).

## Rules

### Precedence, baseline and exceptions

- **GO-1.** Where they conflict, certsync's other standards, which set what its code does and how it stays secure, such as SEC, STS and RN, MUST take precedence over this one, and this one over the guides GO-2 links.
- **GO-2.** Where this standard says nothing, code SHOULD follow [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and [Google's Go style guide](https://google.github.io/styleguide/go/). [Effective Go](https://go.dev/doc/effective_go) is background only, since it predates modules and generics.
- **GO-3.** An exception to a GO rule MUST be approved by the maintainer, and recorded where it applies: in a comment that names the rule and the reason, and in the pull request.
- **GO-4.** A staticcheck finding MUST be fixed, or suppressed by a `//lint:ignore` comment that names the check and the reason, on the narrowest scope that works: a line rather than a file.

### Layout and dependencies

- **GO-5.** `cmd/certsync` MUST do no more than read flags and config, set up [STS-6](status-and-logs.md#logs)'s log handler, wire packages together, log failures at the boundary GO-15 names, and map the outcome to [STS-9](status-and-logs.md#systemd-and-exit-status)'s exit status. The logic MUST live in packages under `internal/`, with short lower-case names other than `util` or `common`, and there MUST be no `pkg/` folder.
- **GO-6.** Dependencies MUST point inward: domain logic, such as names, hashes and certificate checks, MUST NOT import the command line or concrete infrastructure, such as a DNS or ACME client.
- **GO-7.** A package MUST get its dependencies, such as a logger, a clock or a client, through its constructor or its parameters. Package-level variables MUST NOT change once initialised, and `init` MUST NOT have side effects.
- **GO-8.** A package MUST export only the identifiers other packages use, or that its issue says they will use; its own `_test` package doesn't count.
- **GO-9.** An interface or a type parameter MUST be added only for a need that is shown, such as a fake at an edge ([DOD-3](definition-of-done.md#rules)), never for one that may come ([DOD-10, DOD-11](definition-of-done.md#design-principles)). An interface MUST be small, and declared in the package that uses it.

Which libraries certsync uses is for [DEP-1 to DEP-6](dependencies.md#rules) and [SEC-13](security-review.md#code-and-dependencies), the standard library first (DEP-6).

### Errors

- **GO-10.** An error that crosses an abstraction boundary MUST gain context there: what was being done, and to what, such as which file or which name.
- **GO-11.** A function MUST wrap an error with `%w` only when that error is part of its contract, for its callers to test with `errors.Is` or `errors.As`. Otherwise it MUST format it with `%v`, or translate it into an error of its own.
- **GO-12.** Callers MUST tell errors apart with `errors.Is` and `errors.As`. Code MUST NOT branch on an error's text; tests MAY check it, for context (GO-10) and leaks (GO-13).
- **GO-13.** An error from code that may quote a key, a credential, or input that may hold one, such as a URL or a whole config file, MUST be translated, not wrapped or formatted, so it can't reach a log ([SEC-1](security-review.md#secrets-and-keys), [STS-7](status-and-logs.md#logs)). An error MAY quote a plain config value, such as a user or group name.
- **GO-14.** Expected failures, those at startup included, MUST be returned as errors and MUST NOT panic, in `main` neither, so that they end as [STS-9](status-and-logs.md#systemd-and-exit-status)'s diagnostics and exit status. A panic MUST mark only a broken invariant: a bug.

### Logging

- **GO-15.** A failure MUST be logged once, with [STS-6](status-and-logs.md#logs)'s fields, at the operational boundary that handles it: a run of the issuer or the client, or a command. Code below that boundary MUST return the error instead, and MUST NOT both log an error and return it.
- **GO-16.** A package MUST take a `*slog.Logger` only when it has operational events of its own to report, such as a certificate installed, and then through its constructor. certsync's code MUST NOT log through a global logger, such as `slog.Info` or the `log` package.

### Secrets

These rules add to [SEC-1, SEC-3 and SEC-4](security-review.md#secrets-and-keys) and [STS-7](status-and-logs.md#logs), which say where secrets must never go.

- **GO-17.** Private keys, the ACME account key and DNS credentials MUST be handled alike: each held only in unexported fields, and passed no further than its use needs.
- **GO-18.** Each MUST be serialised, such as encoded to PEM, only by the one function whose job that is, such as the one that writes the key's file.
- **GO-19.** A type that holds one of them MUST redact itself through `fmt.Formatter` and `slog.LogValuer`, as defence in depth only. Where the type sits in an unexported field of another struct, fmt's `%v`, `%+v` and `%#v` and slog's text handler skip those hooks and print its contents.
- **GO-20.** Tests MUST show that a secret appears neither in fmt's `%v`, `%+v`, `%#v`, `%s` and `%q` nor in the output of slog's text and JSON handlers, for the type that holds it and for each struct of certsync's that holds that type, directly or through other structs, each as a value and as a pointer.

### Context, concurrency and lifecycle

- **GO-21.** A function that does network I/O, runs a subprocess such as a reload command, waits, or does long-running work MUST take a `context.Context` as its first parameter, and honour it.
- **GO-22.** A context MUST NOT be stored in a struct, and a caller's context MUST NOT be replaced with a new root, such as `context.Background()`.
- **GO-23.** Whoever starts the work MUST own its deadline. A context doesn't make a plain file-system call cancellable, and code and its doc comments MUST NOT suggest it does.
- **GO-24.** Every goroutine MUST have an owner that cancels it and waits for it to end before returning or shutting down, and concurrent work MUST be bounded.
- **GO-25.** A channel MUST be closed only by its sender, and shared mutable state MUST have one owning goroutine or be guarded by a lock.
- **GO-26.** Runs that write persistent state MUST NOT overlap. For the issuer, that is the lock [ADR 0008](../decisions/0008-run-once-or-as-daemon.md) decides on.
- **GO-27.** Whoever opens a resource, such as a file, a connection, a response body, a timer, a lock or a subprocess, MUST close or release it on every path, cancellation and errors included.
- **GO-28.** An error from `Close` or `Sync` that decides whether data was persisted MUST be returned, never dropped.

### Files

Four operations give different guarantees. A temporary file renamed into place, for instance, replaces whatever was there, so it can't stand in for creating without replacing.

- **GO-29.** Code that writes a file MUST use the operation below whose guarantees it needs, and MUST NOT use one in place of another.
- **GO-30.** **Create without replacing**, as for the host key: the file MUST appear at its path whole. It MUST be written to a temporary file in the same folder with its permissions set, synced, and then linked into place, so that it never replaces an existing file, and concurrent creators end with one file.
- **GO-31.** **Replace atomically**, as for the metrics file ([STS-2](status-and-logs.md#metrics)) and the state file beside it: the code MUST write a temporary file in the same folder, and rename it over the old one.
- **GO-32.** **Switch a release**, as the client will, to install a certificate: the switch MUST be one rename, so a reader sees the old release or the new one, never a mix.
- **GO-33.** **Make durable**, where data must survive a crash: the file MUST be synced before it is linked or renamed into place, and its folder after.
- **GO-34.** Each operation's doc comment MUST say how it treats symlinks and how it cleans up after a failure, and its tests MUST cover concurrent use, existing files and failures.
- **GO-35.** Code for one of these operations MUST NOT become a shared helper until a second user needs exactly its guarantees.

### Data

- **GO-36.** Untrusted input, such as CSRs, DNS answers, config and files in watched folders, MUST be validated where it enters, and its size, its retries and the concurrent work it causes MUST be bounded.
- **GO-37.** Config MUST be parsed, defaulted and validated before any work starts.
- **GO-38.** Behaviour that depends on the time MUST take it from an injected clock, and tests MUST NOT wait on the real clock: `time.Sleep` only inside a `testing/synctest` bubble, where time is virtual.
- **GO-39.** A function that keeps a slice, map or pointer it is given, or returns one it keeps, MUST say in its doc comment whether it copies.
- **GO-40.** Output whose order matters, such as records, files, metrics and logs, MUST be deterministic, never in map order.

### Tests

Fakes stay at the edges ([DOD-3](definition-of-done.md#rules)), keys are made fresh ([SEC-2](security-review.md#secrets-and-keys)), and no test data, a fuzz corpus included, holds a secret ([SEC-1](security-review.md#secrets-and-keys)).

- **GO-41.** Tests MUST use only the standard library's testing packages, such as `testing` and `testing/synctest`, and no third-party assertion or test library ([DEP-6](dependencies.md#rules)). They SHOULD be table-driven where cases share a shape, and MUST call `t.Helper()` in helpers and use `t.TempDir()` for files.
- **GO-42.** Test vectors that the issuer and the client share MUST live in the root `testdata/`, and a package's own fixtures in its own `testdata/`.
- **GO-43.** Expected values MUST come from a source independent of the code under test wherever one exists, such as an RFC's example, another tool's output or a value worked out by hand.
- **GO-44.** Tests MUST cover negative and regression cases and, where the code has them, cancellation and shutdown, concurrency, and file-system failures, permissions and no-clobber.
- **GO-45.** Unit tests MUST need neither the public network nor real credentials. Integration tests will run in the test lab, which is planned ([#32](https://github.com/RemkoMolier/certsync/issues/32)).
- **GO-46.** Security-sensitive parsing and normalisation, such as of CSRs, names, DNS records and config, MUST have [native Go fuzz targets](https://go.dev/doc/security/fuzz/), and their saved inputs, in `testdata/fuzz/`, run with ordinary `go test`. Active fuzzing, on a bounded budget, will run separately.
- **GO-47.** The tests MUST pass with the race detector, in shuffled order, and without cgo, as certsync ships ([REL-3](releases.md#what-a-release-ships)).

### Toolchain

- **GO-48.** `go.mod` MUST name the Go patch release that builds and checks certsync in a `toolchain` line, which SHOULD be the latest patch release of its Go version. The line MUST be raised when a patch release fixes an advisory that govulncheck reports, and MUST be the latest before each release ([REL-13](releases.md#what-a-release-ships)).

The line sets a minimum, not an exact release. Under Go's default `GOTOOLCHAIN=auto`, an older local Go [fetches the named release](https://go.dev/doc/toolchain) and a newer one keeps itself, so every build has at least that release's fixes, unless `GOTOOLCHAIN=local`, which ignores the line. In CI, [`actions/setup-go`](https://github.com/actions/setup-go/blob/main/docs/advanced-usage.md) installs exactly the named release and sets `GOTOOLCHAIN=local`. The release workflow, once it exists, will compare `go version` with the line.

## Rationale

Agents write certsync's code in parallel, each from its own brief. Where idiomatic Go leaves a choice open, two of them can choose differently, every brief has to repeat the choice, and a reviewer has no rule to cite. This standard settles each such choice once. Each rule stands on its own reasons, not on which code came first, and the common guides stay its baseline by link, so this file stays short ([DOD-12](definition-of-done.md#design-principles)).

Each failure has one owner: the package returns it with context, and the run logs it once. Logging and returning as well puts one failure in the logs twice; wrapping by habit makes a library's error type part of certsync's contract by accident. GO-16 leaves `slog.SetDefault` open until a dependency logs through slog's default logger; `main` can then point it at STS-6's handler.

The formatting hooks are only a second line. fmt can't call a method on a value it reaches through an unexported field, so a struct that holds a redacting type that way prints the secret, and so does slog's text handler, which formats through fmt. Keeping secrets in few places, and tests of how they print, are what keep them out of logs.

The file operations differ where it matters. A rename replaces what is there. Creating a file exclusively doesn't, but shows it half-written, so a file created without replacing is written aside and linked into place, which fails if the name is taken. Neither a rename nor a link survives a crash without a sync. Naming each operation by its guarantee keeps one from being used for another.

The race detector sees only races in the paths the tests run, hence the concurrency tests. It needs cgo, while certsync ships without it, and parts of the standard library, such as `os/user`, behave differently without cgo, so the tests run both ways.

Each static binary carries the standard library of the Go that built it (REL-3). The `toolchain` line gives every build at least the named release's fixes, unless `GOTOOLCHAIN=local`, and CI exactly that release. Without it, each used whichever release it had: on 13 December 2026, a local go1.27.0 with 21 advisories, and CI's cached go1.27.4 with six.

## Examples

Wrapping only what callers may test for (GO-11, GO-12):

```go
// ErrNoRecord is part of Lookup's contract.
var ErrNoRecord = errors.New("no record")

// Good: callers can test for ErrNoRecord; the DNS library's error stays out
// of the contract. The error comes first, since a failed query isn't an
// empty answer (RN-15).
if err != nil {
    return nil, fmt.Errorf("look up %s: %v", name, err)
}
if len(answer) == 0 {
    return nil, fmt.Errorf("look up %s: %w", name, ErrNoRecord)
}

// Good: the caller tests for the error in the contract.
if errors.Is(err, ErrNoRecord) {
    return nil
}

// Bad: the caller branches on the error's text.
if strings.Contains(err.Error(), "no record") {
    return nil
}
```

Translating an error that quotes its input (GO-13):

```go
// Bad: url.Parse quotes its input, password included:
// parse "https://user:hunter2@dns.example/%zz": invalid URL escape "%zz"
if _, err := url.Parse(endpoint); err != nil {
    return fmt.Errorf("read the DNS endpoint: %v", err)
}

// Good: says what failed, without the input.
if _, err := url.Parse(endpoint); err != nil {
    return errors.New("read the DNS endpoint: not a valid URL")
}
```

Logging an error once (GO-15):

```go
// Bad: logs and returns, so the run logs the same failure again.
if err := writeKey(path, key); err != nil {
    logger.Error("write key", "err", err)
    return err
}

// Good: return it with context, and let the run log it once.
if err := writeKey(path, key); err != nil {
    return fmt.Errorf("write the host key to %s: %v", path, err)
}
```

Redaction is defence in depth only (GO-19, GO-20):

```go
// tsigKey holds a DNS update key, and redacts itself.
type tsigKey struct{ secret string }

func (tsigKey) Format(f fmt.State, _ rune) { io.WriteString(f, "[redacted]") }
func (tsigKey) LogValue() slog.Value       { return slog.StringValue("[redacted]") }

type updater struct {
    server string
    key    tsigKey
}

u := updater{server: "ns1", key: tsigKey{secret: "hunter2"}}
fmt.Printf("%v\n", u.key) // [redacted]
fmt.Printf("%+v\n", u)    // {server:ns1 key:{secret:hunter2}}: the hook is skipped
```

Here `updater` needs hooks of its own, and GO-20's tests catch it if it has none.

## Checks

[`staticcheck.conf`](../../staticcheck.conf) keeps staticcheck's default checks and adds ST1000, ST1003, ST1016, ST1020, ST1021 and ST1022, and the [`Makefile`](../../Makefile)'s `test` target runs `go test -race -shuffle=on ./...` and `CGO_ENABLED=0 go test ./...`. `make check` runs staticcheck, `go vet` and both test runs. Each rule is checked as follows; where a tool is named, the reviewer judges what it can't see.

| Rule | Checked by |
| --- | --- |
| GO-1 | the reviewer |
| GO-2 | staticcheck's default ST checks, and ST1000, ST1003, ST1016, ST1020, ST1021 and ST1022; ST1000 skips `package main`, so the reviewer checks a command's package comment |
| GO-3 | the reviewer |
| GO-4 | staticcheck, which rejects a `//lint:ignore` without a reason and reports one that matches nothing; the reviewer checks its scope |
| GO-5 to GO-9 | the reviewer |
| GO-10 | the reviewer |
| GO-11 | `go vet`'s printf check, for a misused `%w`; the reviewer, for whether to wrap |
| GO-12 | `go vet`'s errorsas check and staticcheck's SA1032, for misused `errors.As` and `errors.Is`; the reviewer, for comparing text |
| GO-13 | a test that the error doesn't hold the input |
| GO-14 | tests of the exit status (STS-9) |
| GO-15, GO-16 | the reviewer |
| GO-17, GO-18 | the reviewer |
| GO-19 | the tests of GO-20 |
| GO-20 | those tests; the reviewer checks that they exist |
| GO-21 | the reviewer |
| GO-22 | the reviewer |
| GO-23 | the reviewer |
| GO-24 | `go test -race`, `go vet`'s waitgroup check, staticcheck's SA2000, and tests of shutdown (GO-44) |
| GO-25 | `go test -race`, `go vet`'s copylocks check, and staticcheck's SA2001 and SA2003 |
| GO-26 | a test that a second run can't start while the first holds the lock |
| GO-27 | `go vet`'s lostcancel check, staticcheck's SA5001, and tests of cancellation (GO-44) |
| GO-28 | tests of failed writes (GO-34), and the reviewer, since a failing `Close` or `Sync` is hard to provoke in a test |
| GO-29 | the reviewer |
| GO-30 to GO-33 | the tests of GO-34 |
| GO-34 | those tests; the reviewer checks the doc comments |
| GO-35 | the reviewer |
| GO-36 | tests, fuzz targets among them (GO-46) |
| GO-37 | a test that bad config stops the run before any work |
| GO-38 | the reviewer |
| GO-39 | the reviewer |
| GO-40 | a test that runs the output twice, or from inputs in another order |
| GO-41 | the reviewer |
| GO-42 to GO-44 | the reviewer |
| GO-45 | the reviewer |
| GO-46 | `go test`, which runs the saved inputs; the reviewer checks that the targets exist |
| GO-47 | `make check`'s two test runs |
| GO-48 | govulncheck in `make check`, which fails on an advisory in a standard-library function the code calls; the reviewer, for whether the line is the latest; the release workflow, once it exists, before each release |

## References

- [RFC #56](https://github.com/RemkoMolier/certsync/issues/56), which set this standard, and the maintainer's review on it; GO-48 from request [#62](https://github.com/RemkoMolier/certsync/issues/62), folded into it.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and [Google's Go style guide](https://google.github.io/styleguide/go/), the baseline.
- [Working with errors in Go 1.13](https://go.dev/blog/go1.13-errors), on `%w`, `errors.Is` and `errors.As`.
- The [context](https://pkg.go.dev/context), [fmt](https://pkg.go.dev/fmt) and [slog](https://pkg.go.dev/log/slog) packages.
- [The race detector](https://go.dev/doc/articles/race_detector) and [Go fuzzing](https://go.dev/doc/security/fuzz/).
- [Go toolchains](https://go.dev/doc/toolchain), on the `toolchain` line and `GOTOOLCHAIN`, and [setup-go's advanced usage](https://github.com/actions/setup-go/blob/main/docs/advanced-usage.md), on which release it installs.
- [Staticcheck's checks](https://staticcheck.dev/docs/checks/) and [its configuration](https://staticcheck.dev/docs/configuration/).
- [Definition of done](definition-of-done.md), [security review](security-review.md), [status and logs](status-and-logs.md), [dependencies](dependencies.md) and [releases](releases.md).
