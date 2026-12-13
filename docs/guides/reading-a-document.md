# Reading a document

A `Document` holds its top-level nodes in `Nodes`, in source order. A
`Node` has a name, entries (arguments and properties, in the order they were
written) and, when it has one, a children block. This guide reads one
document with each of them; the code is
[examples/reading_test.go](../../examples/reading_test.go).

<!-- from examples/reading_test.go -->
```go
doc, _ := kdl.Parse([]byte(`server "api" port=8080 {
    /-route "/old"
    route "/users" methods="GET"
    route "/health"
}
`))
server := doc.Nodes[0]
name := server.Args()[0].Str()
port, _ := server.Prop("port")
n, _ := port.Int64()
fmt.Println(name, n)

for _, route := range server.ChildNodes() {
	if route.CommentedOut {
		fmt.Println("commented out:", route.Args()[0].Str())
		continue
	}
	methods, ok := route.Prop("methods")
	fmt.Println(route.Pos, route.Args()[0].Str(), methods.Str(), ok)
}
```

It prints:

```text
api 8080
commented out: /old
3:5 /users GET true
4:5 /health  false
```

## Arguments and properties

- `Args` returns the arguments in order, leaving out those commented out.
- `Prop` returns a property's value and whether the node has it. When a key
  is written more than once, the rightmost one counts, as KDL says. A
  commented-out property is not found.
- `Entries` holds every argument and property as written, the commented-out
  ones included, each with its `Pos`. An `Entry` is a property when
  `IsProp` is true.

## Values

A `Value` has a `Kind`: string, integer, float, boolean or null. Read it with
the accessor for its kind:

- `Str` for a string.
- `Int64` and `BigInt` for an integer. `Int64` reports false when the
  number does not fit. Numbers of any size are kept as decimal text, which
  `NumberText` returns: `0xff` reads as `255`.
- `Float64` for a float, `Bool` for a boolean and `IsNull` for null.

A value's type annotation, as in `(date)"2026-12-13"`, is in `Type`, with
`Typed` saying whether there is one.

## Children and commented-out elements

`ChildNodes` returns the nodes of the children block, every one, including
those commented out; check `CommentedOut` on each, or pass them through
`Active`. A whole children block commented out with a slashdash is not
lost either: `CommentedBlocks` returns it.

This matters for tools that read a file people edit by hand: something
switched off with `/-` is still there to report on, or to switch back on.
