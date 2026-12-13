package examples_test

import (
	"fmt"

	kdl "github.com/locusipse/kdl-go"
)

func Example_versions() {
	v2, _ := kdl.Parse([]byte("enabled #true\n"))
	v1, _ := kdl.Parse([]byte("enabled true\n"))
	fmt.Println(v2.Version, v1.Version)

	v1.Version = kdl.V2
	fmt.Print(string(v1.Format()))
	// Output:
	// 2 1
	// enabled #true
}
