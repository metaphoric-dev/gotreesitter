package grammargen

import "testing"

func TestImportGoStatementLists(t *testing.T) {
	core := GoCoreGrammar()
	text, err := ExportGrammarJSON(core)
	if err != nil {
		t.Fatal(err)
	}
	g, err := ImportGrammarJSON(text)
	if err != nil {
		t.Fatal(err)
	}
	shipped := mustGenerate(t, core)
	imported := mustGenerate(t, g)
	direct := mustGenerate(t, GoGrammar())
	for _, body := range []string{
		"a(); b()",
		"a(); b();",
		"a(); b(); c()",
		"a(); b(); c(); d()",
		"a(); b(); L1: L2:",
	} {
		t.Run(body, func(t *testing.T) {
			source := "package p; func f() { " + body + " };"
			want := mustParseClean(t, shipped, source).SExpr(shipped)
			got := mustParseClean(t, imported, source).SExpr(imported)
			if got != want {
				t.Errorf("imported tree: %s, want %s", got, want)
			}
			if got := mustParseClean(t, direct, source).SExpr(direct); got != want {
				t.Errorf("direct tree: %s, want %s", got, want)
			}
		})
	}
	source := "package p\nfunc f() { a()\nb()\nc() }\n"
	want := mustParseClean(t, shipped, source).SExpr(shipped)
	if got := mustParseClean(t, imported, source).SExpr(imported); got != want {
		t.Errorf("imported tree: %s, want %s", got, want)
	}
}
