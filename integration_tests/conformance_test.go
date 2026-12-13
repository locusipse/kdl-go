package integration_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	kdl "github.com/locusipse/kdl-go"
)

// TestConformance runs every input of the official suites. An input with an
// expected file must parse, and its canonical form must be that file. An
// input without one must fail to parse.
func TestConformance(t *testing.T) {
	for _, ver := range versions {
		t.Run(ver.dir, func(t *testing.T) {
			for _, in := range files(t, ver.dir, "input") {
				t.Run(name(in), func(t *testing.T) {
					src := read(t, in)
					want, wantErr := os.ReadFile(filepath.Join("testdata", "kdl-org", ver.dir, "expected_kdl", filepath.Base(in)))
					// The version 2 suite also marks failures with a suffix.
					if ver.v == kdl.V2 && strings.HasSuffix(name(in), "_fail") != (wantErr != nil) {
						t.Fatalf("the _fail suffix and the expected file disagree")
					}
					doc, err := kdl.ParseVersion(src, ver.v)
					if wantErr != nil {
						if err == nil {
							t.Fatalf("parsed, but the suite expects a failure\ninput:\n%s", src)
						}
						return
					}
					if err != nil {
						t.Fatalf("parse failed: %v\ninput:\n%s", err, src)
					}
					if got := doc.Format(); !bytes.Equal(got, want) {
						t.Errorf("canonical form differs\ninput:\n%s\ngot:\n%s\nwant:\n%s", src, got, want)
					}
				})
			}
		})
	}
}

// TestExpectedFilesAreCanonical parses each expected file. It is already
// canonical, so formatting it must change nothing.
func TestExpectedFilesAreCanonical(t *testing.T) {
	for _, ver := range versions {
		for _, path := range files(t, ver.dir, "expected_kdl") {
			src := read(t, path)
			doc, err := kdl.ParseVersion(src, ver.v)
			if err != nil {
				t.Errorf("%s/%s: %v", ver.dir, name(path), err)
				continue
			}
			if got := doc.Format(); !bytes.Equal(got, src) {
				t.Errorf("%s/%s: formatting changed a canonical file\ngot:\n%s\nwant:\n%s", ver.dir, name(path), got, src)
			}
		}
	}
}

// TestDetectedVersion parses every valid input without naming a version.
// Whichever version the library picks, the data must be the data the suite
// expects.
func TestDetectedVersion(t *testing.T) {
	for _, ver := range versions {
		for _, path := range files(t, ver.dir, "expected_kdl") {
			src := read(t, filepath.Join("testdata", "kdl-org", ver.dir, "input", filepath.Base(path)))
			doc, err := kdl.Parse(src)
			if err != nil {
				t.Errorf("%s/%s: %v", ver.dir, name(path), err)
				continue
			}
			doc.Version = ver.v
			if got, want := doc.Format(), read(t, path); !bytes.Equal(got, want) {
				t.Errorf("%s/%s: data differs when the version is detected\ngot:\n%s\nwant:\n%s", ver.dir, name(path), got, want)
			}
		}
	}
}

// TestConvertVersion writes every valid version 1 document as version 2 and
// reads it back. The data must survive.
func TestConvertVersion(t *testing.T) {
	for _, path := range files(t, "v1", "expected_kdl") {
		doc, err := kdl.ParseVersion(read(t, path), kdl.V1)
		if err != nil {
			t.Errorf("%s: %v", name(path), err)
			continue
		}
		doc.Version = kdl.V2
		asV2 := doc.Format()
		back, err := kdl.ParseVersion(asV2, kdl.V2)
		if err != nil {
			t.Errorf("%s: the version 2 form does not parse: %v\n%s", name(path), err, asV2)
			continue
		}
		back.Version = kdl.V1
		if got, want := back.Format(), read(t, path); !bytes.Equal(got, want) {
			t.Errorf("%s: data changed on the way through version 2\ngot:\n%s\nwant:\n%s", name(path), got, want)
		}
	}
}
