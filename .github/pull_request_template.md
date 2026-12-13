## What

Briefly describe the change and the motivation.

## Checklist

- [ ] `go vet ./...` and `go test ./...` are green locally, and `gofmt -l .` prints nothing.
- [ ] `CHANGELOG.md` updated under `## Unreleased` for any user-visible change.
- [ ] Added or updated a test for the changed behaviour.
- [ ] Ran a short fuzz (`go test -run '^$' -fuzz FuzzParse -fuzztime 30s .`) if the parser or the writer changed.
- [ ] Noted any compatibility impact on the public API, on what parses, or on what `Bytes` and `Format` write.

## Notes

Anything reviewers should pay particular attention to.
