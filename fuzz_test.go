package kdl

import (
	"os"
	"path/filepath"
	"testing"
)

// FuzzParse checks three things on any input: the parser does not panic, a
// document that parses is written back byte for byte, and its canonical
// form parses again to the same canonical form.
func FuzzParse(f *testing.F) {
	f.Add([]byte(features))
	for _, v := range []string{"v1", "v2"} {
		inputs, _ := filepath.Glob(filepath.Join("integration_tests", "testdata", "kdl-org", v, "input", "*.kdl"))
		for _, in := range inputs {
			if src, err := os.ReadFile(in); err == nil {
				f.Add(src)
			}
		}
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		for _, v := range []Version{V1, V2} {
			doc, err := ParseVersion(src, v)
			if err != nil {
				continue
			}
			if got := doc.Bytes(); string(got) != string(src) {
				t.Fatalf("version %d: round trip changed the source\ngot:  %q\nwant: %q", v, got, src)
			}
			canon := doc.Format()
			again, err := ParseVersion(canon, v)
			if err != nil {
				t.Fatalf("version %d: canonical form does not parse: %v\nsource: %q\ncanonical: %q", v, err, src, canon)
			}
			if got := again.Format(); string(got) != string(canon) {
				t.Fatalf("version %d: canonical form is not stable\nfirst:  %q\nsecond: %q", v, canon, got)
			}
		}
	})
}
