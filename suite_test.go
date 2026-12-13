package kdl

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The official suites are fetched by scripts/fetch-tests.sh. Without them
// these tests fail, unless KDL_SKIP_SUITE is set.
func suiteDir(t *testing.T, version string) string {
	dir := filepath.Join("testdata", "kdl-org", version)
	if _, err := os.Stat(filepath.Join(dir, "input")); err != nil {
		if os.Getenv("KDL_SKIP_SUITE") != "" {
			t.Skip("official test suite not fetched")
		}
		t.Fatalf("official test suite not found in %s: run scripts/fetch-tests.sh", dir)
	}
	return dir
}

func runSuite(t *testing.T, version string, v Version) {
	dir := suiteDir(t, version)
	inputs, err := filepath.Glob(filepath.Join(dir, "input", "*.kdl"))
	if err != nil || len(inputs) == 0 {
		t.Fatalf("no inputs in %s", dir)
	}
	for _, in := range inputs {
		name := strings.TrimSuffix(filepath.Base(in), ".kdl")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(in)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := ParseVersion(src, v)
			want, wantErr := os.ReadFile(filepath.Join(dir, "expected_kdl", name+".kdl"))
			// An input with no expected output must fail to parse. The
			// version 2 suite also marks those with a _fail suffix.
			if strings.HasSuffix(name, "_fail") != (wantErr != nil) {
				if v == V2 {
					t.Fatalf("the _fail suffix and the expected output disagree")
				}
			}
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
				t.Errorf("canonical output differs\ninput:\n%s\ngot:\n%s\nwant:\n%s", src, got, want)
			}
			if got := doc.Bytes(); !bytes.Equal(got, src) {
				t.Errorf("round trip is not byte for byte\ngot:\n%q\nwant:\n%q", got, src)
			}
		})
	}
}

func TestOfficialSuiteV2(t *testing.T) { runSuite(t, "v2", V2) }
func TestOfficialSuiteV1(t *testing.T) { runSuite(t, "v1", V1) }
