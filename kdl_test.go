package kdl

import (
	"errors"
	"testing"
)

const features = `// The game's features.
feature "place-mark" {
    in "rules"
    accept id="place.1" "an empty cell takes the mark"
}

/- feature "share-link" {
    in "ui"   // not this release
}

feature "play" priority=2 /-draft=#true {
    needs "place-mark"
}
`

func mustParse(t *testing.T, src string) *Document {
	t.Helper()
	doc, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return doc
}

func TestCommentedOutNodesAreNodes(t *testing.T) {
	doc := mustParse(t, features)
	if len(doc.Nodes) != 3 {
		t.Fatalf("got %d nodes, want 3", len(doc.Nodes))
	}
	parked := doc.Nodes[1]
	if !parked.CommentedOut || parked.Name != "feature" || parked.Args()[0].Str() != "share-link" {
		t.Errorf("the commented-out node was not kept as a node: %+v", parked)
	}
	if got := parked.ChildNodes()[0].Args()[0].Str(); got != "ui" {
		t.Errorf("child of the commented-out node: got %q, want ui", got)
	}
	if got := len(Active(doc.Nodes)); got != 2 {
		t.Errorf("got %d active nodes, want 2", got)
	}
	play := doc.Nodes[2]
	if len(play.Entries) != 3 || !play.Entries[2].CommentedOut || play.Entries[2].Key != "draft" {
		t.Errorf("the commented-out property was not kept as an entry")
	}
	if _, ok := play.Prop("draft"); ok {
		t.Errorf("a commented-out property was found by Prop")
	}
}

func TestPositions(t *testing.T) {
	doc := mustParse(t, features)
	check := func(what string, got Position, line, col int) {
		t.Helper()
		if got.Line != line || got.Column != col {
			t.Errorf("%s at %s, want %d:%d", what, got, line, col)
		}
	}
	check("first node", doc.Nodes[0].Pos, 2, 1)
	check("its second child", doc.Nodes[0].ChildNodes()[1].Pos, 4, 5)
	check("that child's property", doc.Nodes[0].ChildNodes()[1].Entries[0].Pos, 4, 12)
	check("commented-out node", doc.Nodes[1].Pos, 7, 1)
	check("children block", doc.Nodes[2].Children.Pos, 11, 41)

	// Columns count code points, not bytes.
	doc = mustParse(t, "é ü=1 b\n")
	check("entry after a two-byte name", doc.Nodes[0].Entries[1].Pos, 1, 7)
}

func TestErrorPosition(t *testing.T) {
	_, err := ParseVersion([]byte("a 1\nb {\n  c 1.\n}\n"), V2)
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("got %v, want a *Error", err)
	}
	if e.Pos.Line != 3 || e.Pos.Column != 5 {
		t.Errorf("error at %s, want 3:5", e.Pos)
	}
}

func TestRoundTripIsByteForByte(t *testing.T) {
	for _, src := range []string{
		features,
		"",
		"a",
		"a;b;c",
		"a  1   2\t/* x */ k = (t)\"v\" \\\n   #true { b; c }\r\n",
		"\xEF\xBB\xBF/- kdl-version 2\nnode \"\"\"\n    text\n    \"\"\" 0xf_ #\"raw\"#\n",
		"a {\n\tb /-{ x }  {\n\t\tc 1e3\n\t} /-{ y }\n}\n// end",
	} {
		doc, err := Parse([]byte(src))
		if err != nil {
			t.Errorf("parse %q: %v", src, err)
			continue
		}
		if got := doc.String(); got != src {
			t.Errorf("round trip changed the source\ngot:  %q\nwant: %q", got, src)
		}
	}
}

func TestAnEditRewritesOnlyWhatChanged(t *testing.T) {
	doc := mustParse(t, features)
	play := doc.Nodes[2]
	play.SetProp("priority", NewInt(1))
	play.AddChild(NewNode("needs")).AddArg(NewString("detect outcome"))
	doc.Nodes[1].CommentedOut = false

	want := `// The game's features.
feature "place-mark" {
    in "rules"
    accept id="place.1" "an empty cell takes the mark"
}

feature "share-link" {
    in "ui"   // not this release
}

feature "play" priority=1 /-draft=#true {
    needs "place-mark"
    needs "detect outcome"
}
`
	if got := doc.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestBuildFromNothing(t *testing.T) {
	doc := &Document{}
	n := NewNode("system")
	n.AddArg(NewString("tic-tac-toe"))
	n.SetProp("version", NewString("1.0.0"))
	c := n.AddChild(NewNode("levels"))
	c.AddArg(NewInt(3))
	c.AddArg(NewFloat(1.5))
	c.AddArg(NewBool(true).WithType("flag"))
	c.AddArg(Value{})
	doc.Nodes = append(doc.Nodes, n)
	want := "system tic-tac-toe version=\"1.0.0\" {\n    levels 3 1.5 (flag)#true #null\n}\n"
	if got := doc.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if _, err := ParseVersion(doc.Bytes(), V2); err != nil {
		t.Errorf("the written document does not parse: %v", err)
	}
	doc.Version = V1
	want = "system \"tic-tac-toe\" version=\"1.0.0\" {\n    levels 3 1.5 (flag)true null\n}\n"
	if got := doc.String(); got != want {
		t.Errorf("version 1, got:\n%s\nwant:\n%s", got, want)
	}
	if _, err := ParseVersion(doc.Bytes(), V1); err != nil {
		t.Errorf("the written version 1 document does not parse: %v", err)
	}
}

func TestVersionDetection(t *testing.T) {
	for _, c := range []struct {
		src  string
		want Version
	}{
		{`node "a" #true`, V2},
		{`node "a" true`, V1},
		{`node r#"a"#`, V1},
		{"/- kdl-version 1\nnode \"a\"\n", V1},
		{"/- kdl-version 2\nnode a\n", V2},
		{`node "a"`, V2},
	} {
		doc, err := Parse([]byte(c.src))
		if err != nil {
			t.Errorf("%q: %v", c.src, err)
		} else if doc.Version != c.want {
			t.Errorf("%q parsed as version %d, want %d", c.src, doc.Version, c.want)
		}
	}
	if _, err := Parse([]byte("/- kdl-version 1\nnode a\n")); err == nil {
		t.Errorf("a version 1 marker did not stop a version 2 document from parsing")
	}
}

func TestNumbers(t *testing.T) {
	doc := mustParse(t, "n 0xff -1_000 1.5e3 0x1_0000_0000_0000_0000 #inf")
	args := doc.Nodes[0].Args()
	if i, ok := args[0].Int64(); !ok || i != 255 {
		t.Errorf("0xff: got %d %v", i, ok)
	}
	if i, ok := args[1].Int64(); !ok || i != -1000 {
		t.Errorf("-1_000: got %d %v", i, ok)
	}
	if f, ok := args[2].Float64(); !ok || f != 1500 || args[2].Kind != Float {
		t.Errorf("1.5e3: got %v %v", f, ok)
	}
	if _, ok := args[3].Int64(); ok {
		t.Errorf("2^64 fit in an int64")
	}
	if b, ok := args[3].BigInt(); !ok || b.String() != "18446744073709551616" {
		t.Errorf("2^64: got %v %v", b, ok)
	}
	if f, ok := args[4].Float64(); !ok || f <= 1e308 {
		t.Errorf("#inf: got %v %v", f, ok)
	}
}
