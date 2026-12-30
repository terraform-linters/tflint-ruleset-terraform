package rules

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// isOperation returns whether the expression is an operation, which must be
// parenthesized to be used as an operand of another expression.
func isOperation(expr hcl.Expression) bool {
	switch expr.(type) {
	case *hclsyntax.BinaryOpExpr, *hclsyntax.ConditionalExpr, *hclsyntax.UnaryOpExpr:
		return true
	default:
		return false
	}
}

// isAttributeValue returns whether the source of an expression can be used as an
// attribute value. An expression that contains a line break is valid between the
// delimiters of a template or brackets, but not necessarily outside of them.
func isAttributeValue(src []byte) bool {
	_, diags := hclsyntax.ParseConfig(append([]byte("value = "), src...), "", hcl.InitialPos)
	return !diags.HasErrors()
}
