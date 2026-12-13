package examples_test

import (
	"fmt"

	kdl "github.com/locusipse/kdl-go"
)

func Example_reading() {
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
	// Output:
	// api 8080
	// commented out: /old
	// 3:5 /users GET true
	// 4:5 /health  false
}
