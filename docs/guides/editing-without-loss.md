# Editing without loss

kdl-go changes a document in place and writes it back in one of three ways.
The code is [examples/editing_test.go](../../examples/editing_test.go).

## Change a document and keep the rest

<!-- from examples/editing_test.go -->
```go
doc, _ := kdl.Parse([]byte(`package name=demo {
    // who to ask
    author "Ada"
}
`))
pkg := doc.Nodes[0]
pkg.SetProp("version", kdl.NewString("1.1.0"))
pkg.AddChild(kdl.NewNode("license")).AddArg(kdl.NewString("MIT"))
fmt.Print(string(doc.Bytes()))
```

It prints:

```text
package name=demo version="1.1.0" {
    // who to ask
    author "Ada"
    license MIT
}
```

- `SetProp` changes the property's rightmost entry, or adds one at the end.
- `AddArg` adds an argument after the node's other entries.
- `AddChild` adds a node at the end of the children block, creating the
  block when there is none. `Bytes` writes a new node on its own line,
  indented four spaces for each level.
- `NewNode`, `Arg`, `Prop` and the `New...` value functions build elements
  from nothing. You can also change the fields of a `Node` or `Entry`
  directly, and append to `Nodes`, `Entries` or a block's `Nodes`.

## Three ways to write

| Method | Comments and commented-out elements | Layout | Use it to |
|---|---|---|---|
| `Bytes` | Kept | As written; only changed elements are rewritten | Save a file a person also edits |
| `Tidy` | Kept | One canonical layout: one node to a line, four-space indents | Format a file, like `gofmt` |
| `Format` | Dropped | The canonical form of the official test suite | Compare two documents' data |

<!-- from examples/editing_test.go -->
```go
doc, _ := kdl.Parse([]byte(`package   name=demo {author "Ada";  /-author "Old"
  license MIT  // the licence
}
`))
fmt.Print(string(doc.Tidy()))
fmt.Println("---")
fmt.Print(string(doc.Format()))
```

It prints:

```text
package name=demo {
    author "Ada"
    /-author "Old"
    license MIT // the licence
}
---
package name=demo {
    author Ada
    license MIT
}
```

`Tidy` keeps the entry order and the way each value was written (`"Ada"`
stays quoted). Tidying its result again changes nothing, and the tidied
document parses to the same nodes and values.

## Quoting new strings

Version 2 writes a string without quotes where it can. A file whose authors
quote every string can keep that style for what a program adds: set
`QuoteStrings`, and `Bytes` and `Tidy` write new and changed strings in
quotes. Strings that were parsed and not changed keep their form.

<!-- from examples/editing_test.go -->
```go
doc := &kdl.Document{QuoteStrings: true}
node := kdl.NewNode("name")
node.AddArg(kdl.NewString("demo"))
doc.Nodes = append(doc.Nodes, node)
fmt.Print(string(doc.Bytes()))
```

It prints `name "demo"`.
