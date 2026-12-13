# Versions 1 and 2

KDL has two versions, and kdl-go reads and writes both. The code is
[examples/versions_test.go](../../examples/versions_test.go).

## Which version a document is

`Parse` follows a version marker (`/- kdl-version 2` or `/- kdl-version 1`
as the first line) when there is one. Without one it tries version 2 and
then version 1, and `Document.Version` says which one parsed. When both
fail, the error is the version 2 error. `ParseVersion` parses as the
version you name, and nothing else.

## Converting

`Version` is also the syntax that new and changed elements are written in.
Set it and write the document to convert it:

<!-- from examples/versions_test.go -->
```go
v2, _ := kdl.Parse([]byte("enabled #true\n"))
v1, _ := kdl.Parse([]byte("enabled true\n"))
fmt.Println(v2.Version, v1.Version)

v1.Version = kdl.V2
fmt.Print(string(v1.Format()))
```

It prints:

```text
2 1
enabled #true
```

Use `Format` to convert: it writes every element anew. `Bytes` and `Tidy`
keep unchanged elements as they were written, in their old syntax.
`IsBareIdentifier` says whether a string can be written without quotes in a
given version.
