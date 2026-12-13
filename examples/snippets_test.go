package examples_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// snippet is a Go block in a document, with the example file named in the
// comment line before it: <!-- from examples/<file> -->.
var snippet = regexp.MustCompile("(?m)^<!-- from (examples/[a-z_]+\\.go) -->\n```go\n((?s:.*?))```$")

var goBlock = regexp.MustCompile("(?m)^```go$")

// TestSnippets checks that every Go block in the README and docs/ names
// the example it is copied from, and still appears in that example, one
// indent less.
func TestSnippets(t *testing.T) {
	docs := []string{"../README.md"}
	err := filepath.WalkDir("../docs", func(path string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".md") {
			docs = append(docs, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, doc := range docs {
		text, err := os.ReadFile(doc)
		if err != nil {
			t.Fatal(err)
		}
		blocks := snippet.FindAllStringSubmatch(string(text), -1)
		if want := len(goBlock.FindAllString(string(text), -1)); len(blocks) != want {
			t.Errorf("%s: %d Go blocks, %d of them name their example", doc, want, len(blocks))
		}
		for _, b := range blocks {
			found++
			src, err := os.ReadFile(filepath.Join("..", b[1]))
			if err != nil {
				t.Errorf("%s: %v", doc, err)
				continue
			}
			lines := strings.Split(string(src), "\n")
			for i, l := range lines {
				lines[i] = strings.TrimPrefix(l, "\t")
			}
			if !strings.Contains(strings.Join(lines, "\n"), b[2]) {
				t.Errorf("%s: a snippet is not in %s:\n%s", doc, b[1], b[2])
			}
		}
	}
	if found == 0 {
		t.Error("no snippets found")
	}
}
