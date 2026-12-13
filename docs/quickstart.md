# Quickstart

From nothing to a first document read, changed and written back, in a few
minutes. Every snippet here is from
[examples/quickstart_test.go](../examples/quickstart_test.go), which
`go test ./...` runs.

## Install

kdl-go needs Go 1.22 or newer and nothing else.

```sh
go get github.com/locusipse/kdl-go@v0.1.0
```

Import it under the name `kdl`:

```text
import kdl "github.com/locusipse/kdl-go"
```

## Parse, read, change, write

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

It prints:

```text
2:1 package demo
// The package
package name=demo version="1.1.0"
```

What happened:

1. `Parse` read the document. It has no version marker, so kdl-go tried
   version 2 first, and it parsed.
2. `Active` dropped any node commented out with a slashdash (`/-`); here
   there are none. `doc.Nodes` itself keeps them.
3. The node knows where it starts: line 2, column 1, after the comment.
4. `SetProp` changed one property. `Bytes` wrote the file back with only
   that property rewritten: the comment and the spacing are as they were.

## Next

- [Reading a document](guides/reading-a-document.md): arguments,
  properties, children, numbers and commented-out elements.
- [Editing without loss](guides/editing-without-loss.md): building nodes,
  and choosing between `Bytes`, `Tidy` and `Format`.
- [Versions 1 and 2](guides/versions.md) and
  [errors and positions](guides/errors-and-positions.md).
