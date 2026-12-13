package examples_test

import (
	"fmt"

	kdl "github.com/locusipse/kdl-go"
)

func Example_quickstart() {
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
	// Output:
	// 2:1 package demo
	// // The package
	// package name=demo version="1.1.0"
}
