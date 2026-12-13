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

```go
doc, err := kdl.Parse(src)
if err != nil {
    return err // a *kdl.Error, with a Position
}
for _, n := range kdl.Active(doc.Nodes) {
    fmt.Println(n.Pos, n.Name, n.Args())
}
doc.Nodes[0].SetProp("version", kdl.NewString("1.1.0"))
out := doc.Bytes()
```

`Document.Format` writes the canonical form the official test suite defines:
no comments, sorted properties, decimal numbers.

No dependencies outside the Go standard library.

## Tests

The official test suites live in [kdl-org/kdl](https://github.com/kdl-org/kdl)
under CC BY-SA 4.0 and are not copied here. Fetch them, then run the tests:

```sh
scripts/fetch-tests.sh
go test ./...
```

The script pins one commit for each version: `main` for version 2 and the
`release/v1` branch for version 1. Each input is checked three ways: it
parses or fails as the suite says, its canonical form matches the expected
file, and it round-trips byte for byte.

`go test -fuzz FuzzParse` fuzzes the parser from those inputs.

## Status

The parser, the document model and the writer are in place for both
versions. Not yet: a license, a tagged release, and encoding to and from Go
structs.
