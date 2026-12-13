package grammargen

import "slices"

func useGoRecursiveStatementPrefix(g *Grammar) {
	const list = "_terminated_statements"
	if repeat := g.Rules[list]; repeat != nil && repeat.Kind == RuleRepeat1 {
		g.Rules[list] = Seq(Optional(Sym(list)), repeat.Children[0])
	}
}

func applyGoNestedEmptyLabels(g *Grammar, terminator *Rule) {
	insertBefore := func(anchor, name string, rule *Rule) {
		index := slices.Index(g.RuleOrder, anchor)
		if index == -1 || g.Rules[name] != nil {
			panic("go: cannot insert " + name + " before " + anchor)
		}
		g.RuleOrder = slices.Insert(g.RuleOrder, index, name)
		g.Rules[name] = rule
	}

	emptyLabel := Alias(Sym("empty_labeled_statement"), "labeled_statement", true)
	insertBefore("statement_list", "_terminated_statements", Repeat1(Seq(Sym("_statement"), terminator)))
	if g.TableBuilder != TableBuilderTreeSitter {
		useGoRecursiveStatementPrefix(g)
	}
	g.Define("statement_list", Choice(
		Seq(Sym("_terminated_statements"), Optional(Choice(Sym("_statement"), emptyLabel))),
		Sym("_statement"),
		emptyLabel,
	))
	insertBefore("_statement", "_case_statement_list", Choice(
		Seq(Sym("_terminated_statements"), Optional(Sym("_statement"))),
		Sym("_statement"),
	))
	emptyStatement := g.Rules["empty_labeled_statement"]
	emptyStatement.Children = append(emptyStatement.Children, Optional(emptyLabel))

	insertBefore("type_case", "_type_case_types", CommaSep1(Sym("_type")))
	typeField := g.Rules["type_case"].Children[1]
	typeField.Children[0] = Sym("_type_case_types")

	for _, clause := range []struct{ name, next string }{
		{"expression_case", "default_case"},
		{"default_case", "type_switch_statement"},
		{"type_case", "select_statement"},
		{"communication_case", "_expression"},
	} {
		ordinary := g.Rules[clause.name]
		final := Seq(slices.Clone(ordinary.Children)...)
		insertBefore(clause.next, "_final_"+clause.name, final)
		ordinary.Children[len(ordinary.Children)-1] = Optional(Alias(Sym("_case_statement_list"), "statement_list", true))
	}

	for _, rule := range []struct{ name, clause string }{
		{"expression_switch_statement", "expression_case"},
		{"type_switch_statement", "type_case"},
		{"select_statement", "communication_case"},
	} {
		syntax := g.Rules[rule.name]
		index := len(syntax.Children) - 2
		syntax.Children[index] = Optional(Seq(
			syntax.Children[index],
			Choice(Alias(Sym("_final_"+rule.clause), rule.clause, true), Alias(Sym("_final_default_case"), "default_case", true)),
		))
	}
}
