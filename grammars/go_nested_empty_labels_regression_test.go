//go:build !grammar_subset

package grammars

import (
	"testing"

	gts "github.com/odvcencio/gotreesitter"
)

func TestGoNestedEmptyLabels(t *testing.T) {
	lang := GoLanguage()
	parser := gts.NewParser(lang)
	const nested = "(labeled_statement (label_name) (labeled_statement (label_name)))"
	for _, tc := range []struct{ name, body, want string }{
		{"block", "L:\nL1:\nL2:\n", "(block (statement_list (labeled_statement (label_name) (labeled_statement (label_name) (labeled_statement (label_name))))))"},
		{"after_statement", "\ta()\nL:\nL1:\n", "(block (statement_list (expression_statement (call_expression (identifier) (argument_list))) " + nested + "))"},
		{"expression_case", "\tswitch x {\n\tcase 1:\n\tL:\n\tL1:\n\t}\n", "(block (statement_list (expression_switch_statement (identifier) (expression_case (expression_list (int_literal)) (statement_list " + nested + ")))))"},
		{"default_case", "\tswitch x {\n\tcase 1:\n\tdefault:\n\tL:\n\tL1:\n\t}\n", "(block (statement_list (expression_switch_statement (identifier) (expression_case (expression_list (int_literal))) (default_case (statement_list " + nested + ")))))"},
		{"type_case", "\tswitch v.(type) {\n\tcase int, string:\n\tL:\n\tL1:\n\t}\n", "(block (statement_list (type_switch_statement (identifier) (type_case (type_identifier) (type_identifier) (statement_list " + nested + ")))))"},
		{"communication_case", "\tselect {\n\tcase <-c:\n\tL:\n\tL1:\n\t}\n", "(block (statement_list (select_statement (communication_case (receive_statement (unary_expression (identifier))) (statement_list " + nested + ")))))"},
		{"before_statement", "L:\nL1:\n\ta()\n\tb()\n", "(block (statement_list (labeled_statement (label_name) (labeled_statement (label_name) (expression_statement (call_expression (identifier) (argument_list))))) (expression_statement (call_expression (identifier) (argument_list)))))"},
		{"semicolon_before_case", "\tswitch x {\n\tcase 1:\n\tL:\n\tL1:;\n\tcase 2:\n\t}\n", "(block (statement_list (expression_switch_statement (identifier) (expression_case (expression_list (int_literal)) (statement_list (labeled_statement (label_name) (labeled_statement (label_name) (empty_statement))))) (expression_case (expression_list (int_literal))))))"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("package main\n\nfunc f(x int, v any, c chan int) {\n" + tc.body + "}\n")
			tree, err := parser.Parse(src)
			if err != nil {
				t.Fatal(err)
			}
			defer tree.Release()
			root := tree.RootNode()
			if root.HasError() || root.NamedChildCount() != 2 {
				t.Fatalf("expected a clean function: %s", root.SExpr(lang))
			}
			if got := root.NamedChild(1).ChildByFieldName("body", lang).SExpr(lang); got != tc.want {
				t.Fatalf("body:\n got %s\nwant %s", got, tc.want)
			}
		})
	}

	t.Run("labels_before_another_case", func(t *testing.T) {
		tree, err := parser.Parse([]byte("package main\nfunc f(x int) {\n\tswitch x {\n\tcase 1:\n\tL:\n\tL1:\n\tcase 2:\n\t}\n}\n"))
		if err != nil {
			t.Fatal(err)
		}
		defer tree.Release()
		if !tree.RootNode().HasError() {
			t.Fatal("accepted labels with no statement before another case")
		}
	})
}
