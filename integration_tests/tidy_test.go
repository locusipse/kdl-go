package integration_test

import (
	"bytes"
	"testing"

	kdl "github.com/locusipse/kdl-go"
)

// TestTidy checks Tidy on every valid input of both suites: the tidied
// document parses, reads the same as the original, and tidies to itself.
func TestTidy(t *testing.T) {
	for _, ver := range versions {
		for _, path := range files(t, ver.dir, "input") {
			src := read(t, path)
			doc, err := kdl.ParseVersion(src, ver.v)
			if err != nil {
				continue // an input the suite expects to fail
			}
			t.Run(ver.dir+"/"+name(path), func(t *testing.T) {
				tidy := doc.Tidy()
				again, err := kdl.ParseVersion(tidy, ver.v)
				if err != nil {
					t.Fatalf("the tidied document does not parse: %v\n%s", err, tidy)
				}
				if got, want := again.Format(), doc.Format(); !bytes.Equal(got, want) {
					t.Fatalf("the tidied document reads differently\ntidy:\n%s\ngot:\n%s\nwant:\n%s", tidy, got, want)
				}
				if twice := again.Tidy(); !bytes.Equal(twice, tidy) {
					t.Fatalf("Tidy is not stable\nonce:\n%s\ntwice:\n%s", tidy, twice)
				}
				if commented(doc) != commented(again) {
					t.Fatalf("commented-out elements were lost:\n%s", tidy)
				}
			})
		}
	}
}

func commented(doc *kdl.Document) int {
	n := 0
	walk(doc.Nodes, func(node *kdl.Node) {
		if node.CommentedOut {
			n++
		}
		for _, e := range node.Entries {
			if e.CommentedOut {
				n++
			}
		}
		n += len(node.CommentedBlocks())
	})
	return n
}

// TestTidyExamples runs the same checks on the example documents, which
// carry comments and real layouts.
func TestTidyExamples(t *testing.T) {
	for _, ver := range versions {
		for _, path := range files(t, ver.dir, "examples") {
			doc, err := kdl.ParseVersion(read(t, path), ver.v)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			t.Run(ver.dir+"/"+name(path), func(t *testing.T) {
				tidy := doc.Tidy()
				again, err := kdl.ParseVersion(tidy, ver.v)
				if err != nil {
					t.Fatalf("the tidied document does not parse: %v\n%s", err, tidy)
				}
				if got, want := again.Format(), doc.Format(); !bytes.Equal(got, want) {
					t.Fatalf("the tidied document reads differently")
				}
				if twice := again.Tidy(); !bytes.Equal(twice, tidy) {
					t.Fatalf("Tidy is not stable\nonce:\n%s\ntwice:\n%s", tidy, twice)
				}
			})
		}
	}
}
