# Errors and positions

The code is [examples/errors_test.go](../../examples/errors_test.go).

## Syntax errors

A document that does not parse returns a `*kdl.Error`, with the place it
went wrong in `Pos` and the reason in `Msg`:

<!-- from examples/errors_test.go -->
```go
_, err := kdl.Parse([]byte("node {\n    child \"unclosed\n}\n"))
var syntax *kdl.Error
if errors.As(err, &syntax) {
	fmt.Println(syntax.Pos.Line, syntax.Pos.Column)
	fmt.Println(syntax.Msg)
}
```

It prints:

```text
2 20
a newline in a string must be escaped, or the string written with """
```

## Positions

Every node, entry and children block parsed from a source has a `Pos`: the
line and column where it starts, counted from 1; a column counts code
points, not bytes, and `Offset` is the byte offset from the start of the
source. For an element commented
out with a slashdash, that is the slashdash. `Pos.String()` writes
`line:column`, the form a validator puts in front of its messages.

An element built by a program has the zero `Position`; `IsValid` reports
false for it.
