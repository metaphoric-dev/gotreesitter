//go:build cgo && treesitter_c_parity

package cgoharness

import (
	"testing"

	gotreesitter "github.com/odvcencio/gotreesitter"
)

func TestJavaScriptUsingForInitializerLockedC(t *testing.T) {
	const name = "javascript"
	lang, cLang := ccoreLanguages(t, name)
	for _, tc := range []struct{ name, before, after string }{
		{"single", "for (const x = f();;) {}", "for (using x = f();;) {}"},
		{"multiple", "for (let d1 = open(), d2 = null;;) { break; }", "for (using d1 = open(), d2 = null;;) { break; }"},
		{"await", "for (using d = open();;) { break; }", "for (await using d = open();;) { break; }"},
		{"nonempty", "for (const x = f(); x.ok; x.tick()) {}", "for (using x = f(); x.ok; x.tick()) {}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := []byte(tc.before), []byte(tc.after)
			parser := gotreesitter.NewParser(lang)
			old, err := parser.ParseStrict(before)
			if err != nil {
				t.Fatal(err)
			}
			defer old.Release()
			assertLockedCTreeExact(t, "before", old, lang, parseLockedC(t, name, before))

			fresh, err := gotreesitter.NewParser(lang).ParseStrict(after)
			if err != nil {
				t.Fatal(err)
			}
			defer fresh.Release()
			assertLockedCTreeExact(t, "fresh", fresh, lang, parseLockedC(t, name, after))

			edit := b7GoEdit(ccoreDiffEdit(before, after))
			old.Edit(edit)
			next, err := parser.ParseIncremental(after, old)
			if err != nil {
				t.Fatal(err)
			}
			defer next.Release()
			cNext := registryRouteCIncremental(t, cLang, before, after, edit)
			defer cNext.Close()
			assertLockedCTreeExact(t, "incremental", next, lang, cNext)
		})
	}
}
