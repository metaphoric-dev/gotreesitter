//go:build cgo && treesitter_c_parity

package cgoharness

import (
	"testing"

	gts "github.com/odvcencio/gotreesitter"
)

func TestGoNestedEmptyLabelsLockedCParity(t *testing.T) {
	const prefix = "package main\n\nfunc f(x int, v any, c chan int) {\n"
	for _, tc := range []struct{ name, before, after string }{
		{"block", "L:\n", "L:\nL1:\nL2:\n"},
		{"after_statement", "\ta()\nL:\n", "\ta()\nL:\nL1:\n"},
		{"expression_case", "\tswitch x {\n\tcase 1:\n\tL:\n\t}\n", "\tswitch x {\n\tcase 1:\n\tL:\n\tL1:\n\t}\n"},
		{"default_case", "\tswitch x {\n\tcase 1:\n\tdefault:\n\tL:\n\t}\n", "\tswitch x {\n\tcase 1:\n\tdefault:\n\tL:\n\tL1:\n\t}\n"},
		{"type_case", "\tswitch v.(type) {\n\tcase int, string:\n\tL:\n\t}\n", "\tswitch v.(type) {\n\tcase int, string:\n\tL:\n\tL1:\n\t}\n"},
		{"communication_case", "\tselect {\n\tcase <-c:\n\tL:\n\t}\n", "\tselect {\n\tcase <-c:\n\tL:\n\tL1:\n\t}\n"},
		{"before_statement", "L:\n\ta()\n", "L:\nL1:\n\ta()\n\tb()\n"},
		{"semicolon_before_case", "\tswitch x {\n\tcase 1:\n\tL:;\n\tcase 2:\n\t}\n", "\tswitch x {\n\tcase 1:\n\tL:\n\tL1:;\n\tcase 2:\n\t}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkGoStatementEdit(t, []byte(prefix+tc.before+"}\n"), []byte(prefix+tc.after+"}\n"))
		})
	}

	t.Run("labels_before_another_case", func(t *testing.T) {
		lang, oracle := ccoreLanguages(t, "go")
		src := []byte(prefix + "\tswitch x {\n\tcase 1:\n\tL:\n\tL1:\n\tcase 2:\n\t}\n}\n")
		tree, err := gts.NewParser(lang).Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		defer tree.Release()
		cTree := compactT3ParseC(t, oracle, src)
		defer cTree.Close()
		if !cTree.RootNode().HasError() {
			t.Fatal("locked C accepted labels with no statement before another case")
		}
		assertLockedCTreeExactWithErrors(t, "labels before another case", tree, lang, cTree)
	})
}
