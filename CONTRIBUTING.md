# Contributing to kdl-go

Thanks for your interest in improving kdl-go. It is a small Go library with
no dependencies outside the standard library, so the loop is simple.

By participating, you agree to abide by the [Code of Conduct](CODE_OF_CONDUCT.md).

## Prerequisites

- Go 1.22 or newer.
- Git and a POSIX shell, only for `scripts/update-tests.sh`.

## Build and test

```sh
go vet ./...
gofmt -l .        # must print nothing
go test ./...
```

`go test ./...` runs three sets of tests:

- **Beside the code**, in the root package: single behaviours such as
  numbers, version detection and building a document from nothing.
- **[integration_tests/](integration_tests/)**: whole documents through the
  public API only. They run the official suites and example documents of
  [kdl-org/kdl](https://github.com/kdl-org/kdl), for both versions:
  - **Conformance.** Each input parses or fails as the suite says, and its
    canonical form matches the expected file.
  - **Round trip.** Each document written back unchanged is byte for byte
    the file that was read.
  - **Positions.** Each node, entry and block starts where it says it does.
  - **Edits.** Changing one entry, or commenting out one node, changes
    nothing else in the file, and undoing it restores the file.
  - **Versions.** A document reads the same when the version is detected,
    and a version 1 document survives being written as version 2.
  - **Tidy.** Each document's tidy layout parses to the same document,
    keeps every commented-out element, and tidies to itself.
- **[examples/](examples/)**: the examples the documentation copies its
  snippets from. Each is an `Example` function whose output `go test`
  checks, and `TestSnippets` fails when a Go block in the README or `docs/`
  no longer matches the example it names in the comment line before it
  (`<!-- from examples/<file> -->`). Change the example first, then copy
  the lines into the document.

A change to the parser or the writer should also survive a short fuzz run:

```sh
go test -run '^$' -fuzz FuzzParse -fuzztime 30s .
```

If the fuzzer finds a failure it writes the input under `testdata/fuzz/`.
Commit that file with the fix, so the case stays covered.

## The official test suites

`integration_tests/testdata/kdl-org/` is a copy of the test cases and
examples in [kdl-org/kdl](https://github.com/kdl-org/kdl), with the commits
it came from in its `SOURCE` file. Do not edit those files. To take a newer
upstream suite:

```sh
scripts/update-tests.sh
go test ./...
```

Review the diff. A new or changed case that fails is either a bug here or a
change in the specification; say which in the pull request. Update the suite
in a change of its own, not mixed with other work.

## What a change must keep true

- **Nothing is lost.** A parsed document written back unchanged is byte for
  byte the file that was read.
- **An edit is local.** Changing one element rewrites that element only.
- **Commented-out elements are elements.** Anything behind a slashdash stays
  in the document.
- **Everything has a position.** Nodes, entries, blocks and errors carry a
  line and column.
- **No dependencies.** A feature that needs one is out of scope.

## Pull requests

- One logical change per pull request, on a branch named by intent
  (`feat/`, `fix/`, `ref/`, `docs/`, `test/`, `build/`).
- Add an entry under `## Unreleased` in [CHANGELOG.md](CHANGELOG.md) for any
  change a user can see.
- Give the result of the commands above in the pull request.
- Say when a change breaks compatibility: the public API, what parses, or
  what `Bytes` and `Format` write.
- Sign off every commit (`git commit -s`).

## Reporting bugs

Open an issue with your Go version, the KDL version of the document, and the
smallest document that shows the problem. See [SECURITY.md](SECURITY.md) for
security-sensitive reports.
