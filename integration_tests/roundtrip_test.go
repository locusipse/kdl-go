package integration_test

import (
	"bytes"
	"strings"
	"testing"

	kdl "github.com/locusipse/kdl-go"
)

// documents returns every document of the suite that parses: the valid
// inputs and the examples.
func documents(t *testing.T, version string, v kdl.Version) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, folder := range []string{"input", "examples"} {
		for _, path := range files(t, version, folder) {
			src := read(t, path)
			if _, err := kdl.ParseVersion(src, v); err != nil {
				if folder == "examples" {
					t.Errorf("%s/examples/%s: %v", version, name(path), err)
				}
				continue
			}
			out[folder+"/"+name(path)] = src
		}
	}
	return out
}

// TestRoundTrip writes every document back unchanged. It must be the file
// that was read, byte for byte.
func TestRoundTrip(t *testing.T) {
	for _, ver := range versions {
		for id, src := range documents(t, ver.dir, ver.v) {
			doc, _ := kdl.ParseVersion(src, ver.v)
			if got := doc.Bytes(); !bytes.Equal(got, src) {
				t.Errorf("%s/%s: round trip changed the file\ngot:\n%q\nwant:\n%q", ver.dir, id, got, src)
			}
		}
	}
}

// TestPositions checks that every node, entry and block says where it is:
// its offset must be where its text starts in the source.
func TestPositions(t *testing.T) {
	for _, ver := range versions {
		for id, src := range documents(t, ver.dir, ver.v) {
			doc, _ := kdl.ParseVersion(src, ver.v)
			lines := strings.Count
			walk(doc.Nodes, func(n *kdl.Node) {
				check := func(what string, p kdl.Position, commented bool) {
					if !p.IsValid() || p.Offset >= len(src) {
						t.Errorf("%s/%s: %s has no valid position: %+v", ver.dir, id, what, p)
						return
					}
					if commented != bytes.HasPrefix(src[p.Offset:], []byte("/-")) {
						t.Errorf("%s/%s: %s at %s does not start where its text does", ver.dir, id, what, p)
					}
					// Every newline the library counts is one of these in the
					// suite's documents, except the rarer ones, so only a
					// lower bound can be checked here.
					if min := 1 + lines(string(src[:p.Offset]), "\n"); p.Line < min {
						t.Errorf("%s/%s: %s is on line %d, but %d line feeds precede it", ver.dir, id, what, p.Line, min-1)
					}
				}
				check("node "+n.Name, n.Pos, n.CommentedOut)
				for _, e := range n.Entries {
					check("an entry of "+n.Name, e.Pos, e.CommentedOut)
				}
				if n.Children != nil {
					check("the children of "+n.Name, n.Children.Pos, false)
				}
				for _, b := range n.CommentedBlocks() {
					check("a commented-out block of "+n.Name, b.Pos, true)
				}
			})
		}
	}
}

// TestEditOneEntry changes each entry of each document in turn. Everything
// before the entry and everything after it must stay as it was, and putting
// the old value back must restore the file.
func TestEditOneEntry(t *testing.T) {
	const marker = "changed by the test"
	for _, ver := range versions {
		for id, src := range documents(t, ver.dir, ver.v) {
			doc, _ := kdl.ParseVersion(src, ver.v)
			edits := 0
			walk(doc.Nodes, func(n *kdl.Node) {
				for _, e := range n.Entries {
					if e.CommentedOut || edits >= 200 {
						continue
					}
					edits++
					old := e.Value
					e.Value = kdl.NewString(marker)
					out := doc.Bytes()
					e.Value = old

					before := src[:e.Pos.Offset]
					if !bytes.HasPrefix(out, before) {
						t.Errorf("%s/%s: editing the entry at %s changed text before it", ver.dir, id, e.Pos)
						continue
					}
					i := bytes.Index(out[len(before):], []byte(`"`+marker+`"`))
					if i < 0 {
						t.Errorf("%s/%s: the new value of the entry at %s was not written", ver.dir, id, e.Pos)
						continue
					}
					after := out[len(before)+i+len(marker)+2:]
					if !bytes.HasSuffix(src[e.Pos.Offset:], after) {
						t.Errorf("%s/%s: editing the entry at %s changed text after it\nwritten after it:\n%q", ver.dir, id, e.Pos, after)
					}
					if again, err := kdl.ParseVersion(out, ver.v); err != nil {
						t.Errorf("%s/%s: after editing the entry at %s the document does not parse: %v", ver.dir, id, e.Pos, err)
					} else if len(again.Nodes) != len(doc.Nodes) {
						t.Errorf("%s/%s: editing the entry at %s changed the number of nodes", ver.dir, id, e.Pos)
					}
				}
			})
			if got := doc.Bytes(); !bytes.Equal(got, src) {
				t.Errorf("%s/%s: putting the old values back did not restore the file", ver.dir, id)
			}
		}
	}
}

// TestCommentOutOneNode puts a slashdash before each node of each document
// in turn. Only the slashdash may be added, the node must read back as
// commented out, and removing it must restore the file.
func TestCommentOutOneNode(t *testing.T) {
	for _, ver := range versions {
		for id, src := range documents(t, ver.dir, ver.v) {
			doc, _ := kdl.ParseVersion(src, ver.v)
			var all []*kdl.Node
			walk(doc.Nodes, func(n *kdl.Node) { all = append(all, n) })
			for i, n := range all {
				if n.CommentedOut || i >= 200 {
					continue
				}
				n.CommentedOut = true
				out := doc.Bytes()
				n.CommentedOut = false

				want := string(src[:n.Pos.Offset]) + "/- " + string(src[n.Pos.Offset:])
				if string(out) != want {
					t.Errorf("%s/%s: commenting out the node at %s wrote\n%q\nwant\n%q", ver.dir, id, n.Pos, out, want)
					continue
				}
				again, err := kdl.ParseVersion(out, ver.v)
				if err != nil {
					t.Errorf("%s/%s: after commenting out the node at %s the document does not parse: %v", ver.dir, id, n.Pos, err)
					continue
				}
				var reread []*kdl.Node
				walk(again.Nodes, func(n *kdl.Node) { reread = append(reread, n) })
				if len(reread) != len(all) || !reread[i].CommentedOut || reread[i].Name != n.Name {
					t.Errorf("%s/%s: the node at %s did not read back as commented out", ver.dir, id, n.Pos)
				}
			}
			if got := doc.Bytes(); !bytes.Equal(got, src) {
				t.Errorf("%s/%s: removing the slashdashes did not restore the file", ver.dir, id)
			}
		}
	}
}
