package terraform

import (
	"github.com/hashicorp/go-version"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

// ModuleCall represents a "module" block whose source statically resolved.
//
//   - Source is always a known, non-empty string and SourceAttr is always set.
//   - VersionAttr is set if and only if the block has a version attribute,
//     whatever it evaluates to.
//   - Version holds the constraints the attribute statically resolved to, such
//     as "1.0.0" or ">= 1.0.0". It is empty but not nil when the attribute
//     evaluates to null, which Terraform treats as unset. With VersionAttr
//     set, a nil Version means the value is not statically known (e.g. a const
//     variable supplied at terraform init).
type ModuleCall struct {
	Name        string
	DefRange    hcl.Range
	Source      string
	SourceAttr  *hclext.Attribute
	Version     version.Constraints
	VersionAttr *hclext.Attribute
}

// decodeModuleCall evaluates a module block's source and version. A call
// whose source does not statically resolve to a known, unmarked, non-null,
// non-empty string is returned as nil with no diagnostics, since no rule can
// act on it. Version resolution never discards the call: an unresolvable
// version is represented as VersionAttr set with Version nil. Diagnostics are
// returned for expressions that fail to evaluate and for version strings that
// are not valid constraints.
func decodeModuleCall(runner *Runner, block *hclext.Block) (*ModuleCall, hcl.Diagnostics) {
	source, exists := block.Body.Attributes["source"]
	if !exists {
		return nil, nil
	}

	sourceVal, sourceDiags := evalModuleAttribute(runner, source.Expr)
	if sourceDiags.HasErrors() {
		return nil, sourceDiags
	}
	if !sourceVal.IsKnown() || sourceVal.IsMarked() || sourceVal.IsNull() || sourceVal.AsString() == "" {
		return nil, nil
	}

	module := &ModuleCall{
		Name:       block.Labels[0],
		DefRange:   block.DefRange,
		Source:     sourceVal.AsString(),
		SourceAttr: source,
	}

	versionAttr, exists := block.Body.Attributes["version"]
	if !exists {
		return module, nil
	}
	module.VersionAttr = versionAttr

	versionVal, versionDiags := evalModuleAttribute(runner, versionAttr.Expr)
	if versionDiags.HasErrors() {
		return nil, versionDiags
	}
	if !versionVal.IsKnown() || versionVal.IsMarked() {
		return module, nil
	}
	if versionVal.IsNull() {
		module.Version = version.Constraints{}
		return module, nil
	}

	constraints, err := version.NewConstraint(versionVal.AsString())
	if err != nil {
		return nil, hcl.Diagnostics{{
			Severity: hcl.DiagError,
			Summary:  "Invalid version constraint",
			Detail:   "This string does not use correct version constraint syntax.",
			Subject:  versionAttr.Expr.Range().Ptr(),
		}}
	}
	module.Version = constraints

	return module, nil
}

// evalModuleAttribute evaluates an expression to a string-typed cty.Value,
// which may be unknown, marked, or null.
func evalModuleAttribute(runner *Runner, expr hcl.Expression) (cty.Value, hcl.Diagnostics) {
	var val cty.Value
	if err := runner.EvaluateExpr(expr, &val, nil); err != nil {
		return cty.NilVal, hcl.Diagnostics{{
			Severity: hcl.DiagError,
			Summary:  "Failed to evaluate expression",
			Detail:   err.Error(),
			Subject:  expr.Range().Ptr(),
		}}
	}

	converted, err := convert.Convert(val, cty.String)
	if err != nil {
		return cty.NilVal, hcl.Diagnostics{{
			Severity: hcl.DiagError,
			Summary:  "Expected a string",
			Detail:   "The expression should evaluate to a string.",
			Subject:  expr.Range().Ptr(),
		}}
	}

	return converted, nil
}

// Local represents a single entry from a "locals" block.
type Local struct {
	Name      string
	Attribute *hcl.Attribute
	DefRange  hcl.Range
}

// ProviderRef represents a reference to a provider like `provider = google.europe` in a resource or module.
type ProviderRef struct {
	Name     string
	DefRange hcl.Range
}

// @see https://github.com/hashicorp/terraform/blob/v1.2.7/internal/configs/resource.go#L624-L695
func decodeProviderRef(expr hcl.Expression, defRange hcl.Range) (*ProviderRef, hcl.Diagnostics) {
	expr, diags := shimTraversalInString(expr)
	if diags.HasErrors() {
		return nil, diags
	}

	traversal, diags := hcl.AbsTraversalForExpr(expr)
	if diags.HasErrors() {
		return nil, diags
	}

	return &ProviderRef{
		Name:     traversal.RootName(),
		DefRange: defRange,
	}, nil
}

// @see https://github.com/hashicorp/terraform/blob/v1.2.5/internal/configs/compat_shim.go#L34
func shimTraversalInString(expr hcl.Expression) (hcl.Expression, hcl.Diagnostics) {
	// ObjectConsKeyExpr is a special wrapper type used for keys on object
	// constructors to deal with the fact that naked identifiers are normally
	// handled as "bareword" strings rather than as variable references. Since
	// we know we're interpreting as a traversal anyway (and thus it won't
	// matter whether it's a string or an identifier) we can safely just unwrap
	// here and then process whatever we find inside as normal.
	if ocke, ok := expr.(*hclsyntax.ObjectConsKeyExpr); ok {
		expr = ocke.Wrapped
	}

	if _, ok := expr.(*hclsyntax.TemplateExpr); !ok {
		return expr, nil
	}

	strVal, diags := expr.Value(nil)
	if diags.HasErrors() || strVal.IsNull() || !strVal.IsKnown() {
		// Since we're not even able to attempt a shim here, we'll discard
		// the diagnostics we saw so far and let the caller's own error
		// handling take care of reporting the invalid expression.
		return expr, nil
	}

	// The position handling here isn't _quite_ right because it won't
	// take into account any escape sequences in the literal string, but
	// it should be close enough for any error reporting to make sense.
	srcRange := expr.Range()
	startPos := srcRange.Start // copy
	startPos.Column++          // skip initial quote
	startPos.Byte++            // skip initial quote

	traversal, tDiags := hclsyntax.ParseTraversalAbs(
		[]byte(strVal.AsString()),
		srcRange.Filename,
		startPos,
	)
	diags = append(diags, tDiags...)

	return &hclsyntax.ScopeTraversalExpr{
		Traversal: traversal,
		SrcRange:  srcRange,
	}, diags
}
