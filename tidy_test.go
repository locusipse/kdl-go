package kdl

import "testing"

func TestTidyLayout(t *testing.T) {
	src := "\n\n// The rules.\ndomain \"rules\"   level=\"domain\"{\n  exposes \"rules.api\" {\n    op \"place\" { takes \"cell\"; gives \"outcome\" }\n  }\n\n\n\n  /-  uses \"board\"   // parked\n  intent \"\"\"\n      Prose.\n        Indented.\n      \"\"\"\n}\n\n\n"
	want := "// The rules.\ndomain \"rules\" level=\"domain\" {\n    exposes \"rules.api\" {\n        op \"place\" {\n            takes \"cell\"\n            gives \"outcome\"\n        }\n    }\n\n    /-uses \"board\" // parked\n    intent \"\"\"\n        Prose.\n          Indented.\n        \"\"\"\n}\n"
	doc := mustParse(t, src)
	if got := string(doc.Tidy()); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	again := mustParse(t, want)
	if got := string(again.Tidy()); got != want {
		t.Fatalf("not stable:\n%s", got)
	}
}

func TestTidyAfterEdit(t *testing.T) {
	doc := mustParse(t, "feature \"a\" {\n  accept \"one\"\n}\n")
	doc.Nodes[0].ChildNodes()[0].SetProp("id", NewString("a.1"))
	doc.Nodes[0].AddChild(NewNode("needs")).AddArg(NewString("b"))
	want := "feature a {\n    accept one id=a.1\n    needs b\n}\n"
	if got := string(doc.Tidy()); got != "feature \"a\" {\n    accept \"one\" id=a.1\n    needs b\n}\n" {
		t.Fatalf("got:\n%s\nwant (names as written):\n%s", got, want)
	}
}

func TestQuoteStrings(t *testing.T) {
	doc := mustParse(t, "accept \"one\" at=rules\n")
	doc.QuoteStrings = true
	doc.Nodes[0].SetProp("id", NewString("a.1"))
	doc.Nodes[0].AddArg(NewString("two"))
	if got, want := string(doc.Bytes()), "accept \"one\" at=rules id=\"a.1\" \"two\"\n"; got != want {
		t.Errorf("Bytes: got %q, want %q", got, want)
	}
	if got, want := string(doc.Tidy()), "accept \"one\" at=rules id=\"a.1\" \"two\"\n"; got != want {
		t.Errorf("Tidy: got %q, want %q", got, want)
	}
	if got, want := string(doc.Format()), "accept one two at=rules id=a.1\n"; got != want {
		t.Errorf("Format: got %q, want %q", got, want)
	}
}
