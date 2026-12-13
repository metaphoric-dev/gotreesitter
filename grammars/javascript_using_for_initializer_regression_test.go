package grammars

import "testing"

func TestJavaScriptUsingForInitializer(t *testing.T) {
	for _, tc := range []struct {
		name   string
		src    string
		values []string
	}{
		{"single", "for (using x = f();;) {}", []string{"call_expression"}},
		{"multiple", "for (using d1 = open(), d2 = null;;) { break; }", []string{"call_expression", "null"}},
		{"await", "for (await using d = open();;) { break; }", []string{"call_expression"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree, lang := pinParse(t, "javascript", tc.src)
			defer tree.Release()
			root := tree.RootNode()
			loop := root.NamedChild(0)
			if root.HasErrorOrMissing() || root.EndByte() != uint32(len(tc.src)) || loop == nil || loop.Type(lang) != "for_statement" {
				t.Fatalf("incomplete for statement: %s", root.SExpr(lang))
			}
			init := loop.ChildByFieldName("initializer", lang)
			if init == nil || init.Type(lang) != "using_declaration" || init.NamedChildCount() != len(tc.values) {
				t.Fatalf("want a using initializer with %d bindings: %s", len(tc.values), root.SExpr(lang))
			}
			for i, want := range tc.values {
				binding := init.NamedChild(i)
				value := binding.ChildByFieldName("value", lang)
				if binding.Type(lang) != "variable_declarator" || value == nil || value.Type(lang) != want {
					t.Fatalf("want binding %d with value %s: %s", i, want, root.SExpr(lang))
				}
			}
			if cond := loop.ChildByFieldName("condition", lang); cond == nil || cond.Type(lang) != "empty_statement" {
				t.Fatalf("want an empty condition: %s", root.SExpr(lang))
			}
		})
	}
}
