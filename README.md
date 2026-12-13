# kdl-go

A Go library that reads and writes [KDL](https://kdl.dev), versions 1 and 2,
without losing anything that was in the file.

- **Both versions.** `Parse` reads either. A version marker decides; without
  one it tries version 2 and then version 1.
- **Commented-out elements stay.** A node, an argument, a property or a
  children block behind a slashdash (`/-`) is in the document, marked
  `CommentedOut`.
- **Positions.** Every node, entry and children block has its line and
  column, and so does every syntax error.
- **Byte-for-byte round trip.** A parsed document written back unchanged is
  the file that was read. After an edit, only the changed elements are
  rewritten; comments and spacing elsewhere stay as they were.

`Document.Format` writes the canonical form the official test suite defines:
no comments, sorted properties, decimal numbers. `Document.Tidy` writes one
canonical layout that keeps everything a reader wrote: comments,
commented-out elements, entry order and the way each value was written, with
one node to a line and four-space indents.

No dependencies outside the Go standard library.

## Status

The parser, the document model and the writer are in place for both
versions, and pass the official KDL test suites; the first release is
v0.1.0 (2026-12-13). Not yet: encoding to and from Go structs.

## Getting started

kdl-go needs Go 1.22 or newer.

```sh
go get github.com/locusipse/kdl-go@v0.1.0
```

Parse a document, read a node, change one property and write the file back
([examples/quickstart_test.go](examples/quickstart_test.go)):

<!-- from examples/quickstart_test.go -->
```go
src := []byte(`// The package
package name=demo version="1.0.0"
`)
doc, err := kdl.Parse(src)
if err != nil {
	fmt.Println(err) // a *kdl.Error, with the line and column
	return
}
pkg := kdl.Active(doc.Nodes)[0]
name, _ := pkg.Prop("name")
fmt.Println(pkg.Pos, pkg.Name, name.Str())

pkg.SetProp("version", kdl.NewString("1.1.0"))
fmt.Print(string(doc.Bytes()))
```

It prints the node's position, name and property, then the file with only
the version changed; the comment stays:

```text
2:1 package demo
// The package
package name=demo version="1.1.0"
```

## Documentation

| Document | What it covers |
|---|---|
| [Quickstart](docs/quickstart.md) | Install, parse, read, edit and write a first document |
| [Reading a document](docs/guides/reading-a-document.md) | Nodes, arguments, properties, children, values and commented-out elements |
| [Editing without loss](docs/guides/editing-without-loss.md) | Changing a document, and the three ways to write it: `Bytes`, `Tidy` and `Format` |
| [Versions 1 and 2](docs/guides/versions.md) | How the version is detected, and converting between them |
| [Errors and positions](docs/guides/errors-and-positions.md) | Syntax errors and where every element starts |
| [Examples](examples/) | Every snippet above, as code that `go test` runs |
| [API reference](https://pkg.go.dev/github.com/locusipse/kdl-go) | Every exported name (`go doc github.com/locusipse/kdl-go`) |
| [CONTRIBUTING](CONTRIBUTING.md) | Building, the test suites, fuzzing and pull requests |
| [CHANGELOG](CHANGELOG.md) | What changed in each release |
| [Security policy](SECURITY.md), [Code of Conduct](CODE_OF_CONDUCT.md) | Reporting a vulnerability; how contributors are expected to behave |

## License

[MIT](LICENSE). The official KDL test suites copied under
`integration_tests/testdata/kdl-org/` are the work of the KDL contributors
and are licensed
[CC BY-SA 4.0](integration_tests/testdata/kdl-org/LICENSE.md).
