package coverage

import "strings"

// Syntax categories of the grammar rows: a handful per language, so a badge says where the gaps are.
// A kind gets its category from the first matching rule; a kind no rule matches is "other",
// and a test keeps "other" to the kinds that really are none of the rest (comments and the like).
var categoryOrder = map[string][]string{
	"go":   {"statements", "expressions", "declarations", "types", "other"},
	"dart": {"statements", "expressions", "declarations", "patterns", "types", "async", "other"},
	// the Rust Reference chapters (a kind is chapter/path.Production)
	"rust": {"expressions", "statements", "patterns", "items", "types", "paths", "attributes", "macros", "lexical", "other"},
}

type rule struct {
	prefix, suffix, exact string
	cat                   string
}

func (r rule) match(kind string) bool {
	switch {
	case r.exact != "":
		return kind == r.exact
	case r.prefix != "":
		return strings.HasPrefix(kind, r.prefix)
	}
	return strings.HasSuffix(kind, r.suffix)
}

var categoryRules = map[string][]rule{
	"go": {
		{exact: "CaseClause", cat: "statements"}, {exact: "CommClause", cat: "statements"},
		{suffix: "Stmt", cat: "statements"}, {suffix: "Expr", cat: "expressions"},
		{suffix: "Lit", cat: "expressions"}, {exact: "Ident", cat: "expressions"}, {exact: "Ellipsis", cat: "expressions"},
		{suffix: "Type", cat: "types"},
		{suffix: "Decl", cat: "declarations"}, {suffix: "Spec", cat: "declarations"},
		{exact: "Field", cat: "declarations"}, {exact: "FieldList", cat: "declarations"},
		{exact: "File", cat: "declarations"}, {exact: "Package", cat: "declarations"},
	},
	"rust": {
		{prefix: "expressions", cat: "expressions"}, {prefix: "statements", cat: "statements"},
		{prefix: "patterns", cat: "patterns"}, {prefix: "items", cat: "items"},
		{prefix: "crates-and-source-files", cat: "items"}, {prefix: "visibility-and-privacy", cat: "items"},
		{prefix: "types", cat: "types"}, {prefix: "trait-bounds", cat: "types"}, {prefix: "paths", cat: "paths"},
		{prefix: "attributes", cat: "attributes"}, {prefix: "conditional-compilation", cat: "attributes"},
		{prefix: "macros", cat: "macros"}, {prefix: "procedural-macros", cat: "macros"}, {prefix: "inline-assembly", cat: "macros"},
		{prefix: "tokens", cat: "lexical"}, {prefix: "whitespace", cat: "lexical"}, {prefix: "comments", cat: "lexical"},
		{prefix: "identifiers", cat: "lexical"}, {prefix: "keywords", cat: "lexical"}, {prefix: "input-format", cat: "lexical"},
		{prefix: "shebang", cat: "lexical"}, {prefix: "notation", cat: "lexical"},
	},
	"dart": {
		{exact: "AwaitExpression", cat: "async"}, {exact: "YieldStatement", cat: "async"},
		{exact: "CommentReference", cat: "other"}, // doc-comment syntax, not code
		{exact: "SwitchExpression", cat: "expressions"}, {exact: "SwitchExpressionCase", cat: "expressions"},
		{exact: "ConstructorReference", cat: "expressions"},
		{exact: "ForEachPartsWithPattern", cat: "statements"}, {exact: "ForPartsWithPattern", cat: "statements"},
		{exact: "PatternAssignment", cat: "expressions"},
		{exact: "PatternVariableDeclaration", cat: "declarations"},
		{exact: "PatternVariableDeclarationStatement", cat: "statements"},
		{suffix: "Pattern", cat: "patterns"}, {prefix: "PatternField", cat: "patterns"},
		{exact: "PatternFieldName", cat: "patterns"}, {exact: "RestPatternElement", cat: "patterns"},
		{exact: "WhenClause", cat: "patterns"}, {exact: "MapPatternEntry", cat: "patterns"},
		{suffix: "TypeAlias", cat: "declarations"},
		{prefix: "RecordTypeAnnotation", cat: "types"}, {suffix: "NamedType", cat: "types"},
		{exact: "GenericFunctionType", cat: "types"}, {prefix: "TypeArgument", cat: "types"},
		{prefix: "TypeParameter", cat: "types"}, {exact: "NameWithTypeParameters", cat: "types"},
		{suffix: "Statement", cat: "statements"}, {prefix: "ForParts", cat: "statements"},
		{prefix: "ForEachParts", cat: "statements"}, {exact: "CatchClause", cat: "statements"},
		{exact: "CatchClauseParameter", cat: "statements"}, {prefix: "Switch", cat: "statements"},
		{exact: "Block", cat: "statements"}, {exact: "CaseClause", cat: "statements"},
		{exact: "Label", cat: "statements"},
		{suffix: "Declaration", cat: "declarations"}, {suffix: "Directive", cat: "declarations"},
		{suffix: "Clause", cat: "declarations"}, {suffix: "Combinator", cat: "declarations"},
		{suffix: "Body", cat: "declarations"}, {prefix: "FormalParameter", cat: "declarations"},
		{suffix: "FormalParameter", cat: "declarations"}, {prefix: "FunctionTypedFormal", cat: "declarations"},
		{prefix: "EnumConstant", cat: "declarations"}, {prefix: "PrimaryConstructor", cat: "declarations"},
		{prefix: "Constructor", cat: "declarations"}, {exact: "Configuration", cat: "declarations"},
		{exact: "DottedName", cat: "declarations"}, {exact: "CompilationUnit", cat: "declarations"},
		{exact: "ScriptTag", cat: "declarations"}, {exact: "Annotation", cat: "declarations"},
		{exact: "AssertInitializer", cat: "declarations"}, {exact: "DeclaredIdentifier", cat: "declarations"},
		{prefix: "VariableDeclaration", cat: "declarations"}, {exact: "RedirectingConstructorInvocation", cat: "declarations"},
		{exact: "SuperConstructorInvocation", cat: "declarations"},
		{suffix: "Expression", cat: "expressions"}, {suffix: "Literal", cat: "expressions"},
		{suffix: "Identifier", cat: "expressions"}, {suffix: "Invocation", cat: "expressions"},
		{suffix: "Reference", cat: "expressions"}, {suffix: "Element", cat: "expressions"},
		{suffix: "Access", cat: "expressions"}, {suffix: "Entry", cat: "expressions"},
		{suffix: "Argument", cat: "expressions"}, {suffix: "ArgumentList", cat: "expressions"},
		{exact: "AdjacentStrings", cat: "expressions"}, {exact: "StringInterpolation", cat: "expressions"},
		{exact: "ExtensionOverride", cat: "expressions"}, {exact: "InterpolationString", cat: "expressions"},
		{prefix: "RecordLiteral", cat: "expressions"}, {exact: "ImplicitCallReference", cat: "expressions"},
	},
}

// KindCategory returns the category of a grammar row's kind.
func KindCategory(lang, kind string) string {
	for _, r := range categoryRules[lang] {
		if r.match(kind) {
			return r.cat
		}
	}
	return "other"
}
