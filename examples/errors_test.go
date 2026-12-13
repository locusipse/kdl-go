package examples_test

import (
	"errors"
	"fmt"

	kdl "github.com/locusipse/kdl-go"
)

func Example_errors() {
	_, err := kdl.Parse([]byte("node {\n    child \"unclosed\n}\n"))
	var syntax *kdl.Error
	if errors.As(err, &syntax) {
		fmt.Println(syntax.Pos.Line, syntax.Pos.Column)
		fmt.Println(syntax.Msg)
	}
	// Output:
	// 2 20
	// a newline in a string must be escaped, or the string written with """
}
