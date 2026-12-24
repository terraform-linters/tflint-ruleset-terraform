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
