// Package integration_test runs whole documents through the library's
// public API: the official KDL suites and example documents, copied into
// testdata/kdl-org by scripts/update-tests.sh.
package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	kdl "github.com/locusipse/kdl-go"
)

var versions = []struct {
	dir string
	v   kdl.Version
}{
	{"v1", kdl.V1},
	{"v2", kdl.V2},
}

// files returns the .kdl files of one folder of the official suite. A
// missing or empty folder fails the test, so a broken copy cannot pass.
func files(t *testing.T, version, folder string) []string {
	t.Helper()
	pattern := filepath.Join("testdata", "kdl-org", version, folder, "*.kdl")
	paths, err := filepath.Glob(pattern)
	if err != nil || len(paths) == 0 {
		t.Fatalf("no files match %s: run scripts/update-tests.sh", pattern)
	}
	return paths
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func name(path string) string { return strings.TrimSuffix(filepath.Base(path), ".kdl") }

// walk calls f on every node of the tree, parents first, commented out or
// not.
func walk(nodes []*kdl.Node, f func(*kdl.Node)) {
	for _, n := range nodes {
		f(n)
		walk(n.ChildNodes(), f)
		for _, b := range n.CommentedBlocks() {
			walk(b.Nodes, f)
		}
	}
}
