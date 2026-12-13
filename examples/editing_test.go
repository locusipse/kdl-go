package examples_test

import (
	"fmt"

	kdl "github.com/locusipse/kdl-go"
)

func Example_editing() {
	doc, _ := kdl.Parse([]byte(`package name=demo {
    // who to ask
    author "Ada"
}
`))
	pkg := doc.Nodes[0]
	pkg.SetProp("version", kdl.NewString("1.1.0"))
	pkg.AddChild(kdl.NewNode("license")).AddArg(kdl.NewString("MIT"))
	fmt.Print(string(doc.Bytes()))
	// Output:
	// package name=demo version="1.1.0" {
	//     // who to ask
	//     author "Ada"
	//     license MIT
	// }
}

func Example_tidy() {
	doc, _ := kdl.Parse([]byte(`package   name=demo {author "Ada";  /-author "Old"
  license MIT  // the licence
}
`))
	fmt.Print(string(doc.Tidy()))
	fmt.Println("---")
	fmt.Print(string(doc.Format()))
	// Output:
	// package name=demo {
	//     author "Ada"
	//     /-author "Old"
	//     license MIT // the licence
	// }
	// ---
	// package name=demo {
	//     author Ada
	//     license MIT
	// }
}

func Example_quoteStrings() {
	doc := &kdl.Document{QuoteStrings: true}
	node := kdl.NewNode("name")
	node.AddArg(kdl.NewString("demo"))
	doc.Nodes = append(doc.Nodes, node)
	fmt.Print(string(doc.Bytes()))
	// Output:
	// name "demo"
}
