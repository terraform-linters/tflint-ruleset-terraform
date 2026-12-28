package rules

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/terraform/addrs"
	"github.com/terraform-linters/tflint-plugin-sdk/terraform/lang"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/terraform-linters/tflint-ruleset-terraform/project"
	"github.com/terraform-linters/tflint-ruleset-terraform/terraform"
)

// TerraformUnusedDeclarationsRule checks whether variables, data sources, ephemeral resources, or locals are declared but unused
type TerraformUnusedDeclarationsRule struct {
	tflint.DefaultRule
}

type declarations struct {
	Variables          map[string]*hclext.Block
	DataResources      map[string]*hclext.Block
	EphemeralResources map[string]*hclext.Block
	Locals             map[string]*terraform.Local
	ProviderAliases    map[string]*hclext.Block
}

// NewTerraformUnusedDeclarationsRule returns a new rule
func NewTerraformUnusedDeclarationsRule() *TerraformUnusedDeclarationsRule {
	return &TerraformUnusedDeclarationsRule{}
}

// Name returns the rule name
func (r *TerraformUnusedDeclarationsRule) Name() string {
	return "terraform_unused_declarations"
}

// Enabled returns whether the rule is enabled by default
func (r *TerraformUnusedDeclarationsRule) Enabled() bool {
	return true
}

// Severity returns the rule severity
func (r *TerraformUnusedDeclarationsRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule reference link
func (r *TerraformUnusedDeclarationsRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check emits issues for any variables, locals, data sources, and ephemeral resources that are declared but not used
func (r *TerraformUnusedDeclarationsRule) Check(rr tflint.Runner) error {
	runner := rr.(*terraform.Runner)

	path, err := runner.GetModulePath()
	if err != nil {
		return err
	}
	if !path.IsRoot() {
		// This rule does not evaluate child modules.
		return nil
	}

	decl, err := r.declarations(runner)
	if err != nil {
		return err
	}
	diags := runner.WalkExpressions(tflint.ExprWalkFunc(func(expr hcl.Expression) hcl.Diagnostics {
		r.checkForRefsInExpr(expr, decl)
		return nil
	}))
	if diags.HasErrors() {
		return diags
	}

	if err := r.removeUsedProviderAliases(runner, decl); err != nil {
		return err
	}

	for _, variable := range decl.Variables {
		if err := runner.EmitIssueWithFix(
			r,
			fmt.Sprintf(`variable "%s" is declared but not used`, variable.Labels[0]),
			variable.DefRange,
			func(f tflint.Fixer) error { return f.RemoveExtBlock(variable) },
		); err != nil {
			return err
		}
	}
	for _, data := range decl.DataResources {
		if err := runner.EmitIssueWithFix(
			r,
			fmt.Sprintf(`data "%s" "%s" is declared but not used`, data.Labels[0], data.Labels[1]),
			data.DefRange,
			func(f tflint.Fixer) error { return f.RemoveExtBlock(data) },
		); err != nil {
			return err
		}
	}
	for _, ephemeral := range decl.EphemeralResources {
		if err := runner.EmitIssueWithFix(
			r,
			fmt.Sprintf(`ephemeral "%s" "%s" is declared but not used`, ephemeral.Labels[0], ephemeral.Labels[1]),
			ephemeral.DefRange,
			func(f tflint.Fixer) error { return f.RemoveExtBlock(ephemeral) },
		); err != nil {
			return err
		}
	}
	for _, local := range decl.Locals {
		if err := runner.EmitIssueWithFix(
			r,
			fmt.Sprintf(`local.%s is declared but not used`, local.Name),
			local.DefRange,
			func(f tflint.Fixer) error { return f.RemoveAttribute(local.Attribute) },
		); err != nil {
			return err
		}
	}
	for _, provider := range decl.ProviderAliases {
		aliasAttr := provider.Body.Attributes["alias"]
		var aliasName string
		if diags := gohcl.DecodeExpression(aliasAttr.Expr, nil, &aliasName); diags.HasErrors() {
			continue
		}
		if err := runner.EmitIssueWithFix(
			r,
			fmt.Sprintf(`provider "%s" with alias "%s" is declared but not used`, provider.Labels[0], aliasName),
			provider.DefRange,
			func(f tflint.Fixer) error { return f.RemoveExtBlock(provider) },
		); err != nil {
			return err
		}
	}

	return nil
}

func (r *TerraformUnusedDeclarationsRule) declarations(runner *terraform.Runner) (*declarations, error) {
	decl := &declarations{
		Variables:          map[string]*hclext.Block{},
		DataResources:      map[string]*hclext.Block{},
		EphemeralResources: map[string]*hclext.Block{},
		Locals:             map[string]*terraform.Local{},
		ProviderAliases:    map[string]*hclext.Block{},
	}

	body, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{
				Type:       "variable",
				LabelNames: []string{"name"},
				Body: &hclext.BodySchema{
					Blocks: []hclext.BlockSchema{
						{
							Type: "validation",
							Body: &hclext.BodySchema{
								Attributes: []hclext.AttributeSchema{
									{Name: "condition"},
									{Name: "error_message"},
								},
							},
						},
					},
				},
			},
			{
				Type:       "data",
				LabelNames: []string{"type", "name"},
				Body:       &hclext.BodySchema{},
			},
			{
				Type:       "ephemeral",
				LabelNames: []string{"type", "name"},
				Body:       &hclext.BodySchema{},
			},
			{
				Type:       "check",
				LabelNames: []string{"name"},
				Body: &hclext.BodySchema{
					Blocks: []hclext.BlockSchema{
						{
							Type:       "data",
							LabelNames: []string{"type", "name"},
							Body:       &hclext.BodySchema{},
						},
					},
				},
			},
			{
				Type:       "provider",
				LabelNames: []string{"name"},
				Body: &hclext.BodySchema{
					Attributes: []hclext.AttributeSchema{
						{Name: "alias"},
					},
				},
			},
		},
	}, &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone})
	if err != nil {
		return decl, err
	}

	for _, block := range body.Blocks {
		switch block.Type {
		case "variable":
			decl.Variables[block.Labels[0]] = block
		case "data":
			decl.DataResources[fmt.Sprintf("data.%s.%s", block.Labels[0], block.Labels[1])] = block
		case "ephemeral":
			decl.EphemeralResources[fmt.Sprintf("ephemeral.%s.%s", block.Labels[0], block.Labels[1])] = block
		case "check":
			for _, data := range block.Body.Blocks {
				// Scoped data source addresses are unique in the module
				decl.DataResources[fmt.Sprintf("data.%s.%s", data.Labels[0], data.Labels[1])] = data
			}
		case "provider":
			// Only track providers with aliases
			if aliasAttr, exists := block.Body.Attributes["alias"]; exists {
				var aliasName string
				if diags := gohcl.DecodeExpression(aliasAttr.Expr, nil, &aliasName); !diags.HasErrors() {
					decl.ProviderAliases[fmt.Sprintf("%s.%s", block.Labels[0], aliasName)] = block
				}
			}
		default:
			panic("unreachable")
		}
	}

	locals, diags := runner.GetLocals()
	if diags.HasErrors() {
		return decl, diags
	}
	decl.Locals = locals

	return decl, nil
}

// removeUsedProviderAliases queries resource, data, ephemeral, action, and module blocks for provider
// references and removes matching aliases from declarations. This handles .tf.json
// files where WalkExpressions only visits top-level attributes and doesn't recurse
// into nested JSON objects.
func (r *TerraformUnusedDeclarationsRule) removeUsedProviderAliases(runner *terraform.Runner, decl *declarations) error {
	if len(decl.ProviderAliases) == 0 {
		return nil
	}

	body, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{
				Type:       "resource",
				LabelNames: []string{"type", "name"},
				Body: &hclext.BodySchema{
					Attributes: []hclext.AttributeSchema{{Name: "provider"}},
				},
			},
			{
				Type:       "data",
				LabelNames: []string{"type", "name"},
				Body: &hclext.BodySchema{
					Attributes: []hclext.AttributeSchema{{Name: "provider"}},
				},
			},
			{
				Type:       "ephemeral",
				LabelNames: []string{"type", "name"},
				Body: &hclext.BodySchema{
					Attributes: []hclext.AttributeSchema{{Name: "provider"}},
				},
			},
			{
				Type:       "action",
				LabelNames: []string{"type", "name"},
				Body: &hclext.BodySchema{
					Attributes: []hclext.AttributeSchema{{Name: "provider"}},
				},
			},
			{
				Type:       "check",
				LabelNames: []string{"name"},
				Body: &hclext.BodySchema{
					Blocks: []hclext.BlockSchema{
						{
							Type:       "data",
							LabelNames: []string{"type", "name"},
							Body: &hclext.BodySchema{
								Attributes: []hclext.AttributeSchema{{Name: "provider"}},
							},
						},
					},
				},
			},
			{
				Type:       "module",
				LabelNames: []string{"name"},
				Body: &hclext.BodySchema{
					Attributes: []hclext.AttributeSchema{{Name: "providers"}},
				},
			},
		},
	}, &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone})
	if err != nil {
		return err
	}

	for _, block := range body.Blocks {
		switch block.Type {
		case "resource", "data", "ephemeral", "action":
			if attr, exists := block.Body.Attributes["provider"]; exists {
				deleteProviderAliasFromExpr(attr.Expr, decl)
			}
		case "check":
			for _, data := range block.Body.Blocks {
				if attr, exists := data.Body.Attributes["provider"]; exists {
					deleteProviderAliasFromExpr(attr.Expr, decl)
				}
			}
		case "module":
			if attr, exists := block.Body.Attributes["providers"]; exists {
				pairs, diags := hcl.ExprMap(attr.Expr)
				if diags.HasErrors() {
					continue
				}
				for _, pair := range pairs {
					deleteProviderAliasFromExpr(pair.Value, decl)
				}
			}
		}
	}

	return nil
}

// deleteProviderAliasFromExpr parses a provider reference from an expression and
// removes it from declarations. It handles both native HCL traversals (aws.west)
// and JSON string literals ("aws.west").
func deleteProviderAliasFromExpr(expr hcl.Expression, decl *declarations) {
	traversal, diags := hcl.AbsTraversalForExpr(expr)
	if diags != nil {
		var str string
		if diags := gohcl.DecodeExpression(expr, nil, &str); !diags.HasErrors() {
			traversal, _ = hclsyntax.ParseTraversalAbs([]byte(str), "", hcl.Pos{})
		}
	}
	if len(traversal) == 2 {
		if attr, ok := traversal[1].(hcl.TraverseAttr); ok {
			providerRef := fmt.Sprintf("%s.%s", traversal.RootName(), attr.Name)
			delete(decl.ProviderAliases, providerRef)
		}
	}
}

func (r *TerraformUnusedDeclarationsRule) checkForRefsInExpr(expr hcl.Expression, decl *declarations) {
	// Check for provider alias references (e.g., aws.west in provider = aws.west)
	if traversal, diags := hcl.AbsTraversalForExpr(expr); diags == nil && len(traversal) == 2 {
		if attr, ok := traversal[1].(hcl.TraverseAttr); ok {
			// Provider aliases are referenced as <provider>.<alias> (2 parts)
			providerRef := fmt.Sprintf("%s.%s", traversal.RootName(), attr.Name)
			delete(decl.ProviderAliases, providerRef)
		}
	}

	// The SDK parses ephemeral.TYPE.NAME as a managed resource of type "ephemeral",
	// so match the traversals directly.
	for _, traversal := range expr.Variables() {
		if traversal.RootName() != "ephemeral" || len(traversal) < 3 {
			continue
		}
		typeAttr, typeOk := traversal[1].(hcl.TraverseAttr)
		nameAttr, nameOk := traversal[2].(hcl.TraverseAttr)
		if typeOk && nameOk {
			delete(decl.EphemeralResources, fmt.Sprintf("ephemeral.%s.%s", typeAttr.Name, nameAttr.Name))
		}
	}

ReferenceLoop:
	for _, ref := range lang.ReferencesInExpr(expr) {
		switch sub := ref.Subject.(type) {
		case addrs.InputVariable:
			// Input variables can refer to themselves as var.NAME inside validation blocks.
			// Do not mark such expressions as used, skip to next reference.
			if varBlock, exists := decl.Variables[sub.Name]; exists {
				for _, validationBlock := range varBlock.Body.Blocks {
					for _, attr := range validationBlock.Body.Attributes {
						if attr.Expr.Range().Overlaps(expr.Range()) {
							continue ReferenceLoop
						}
					}
				}
			}
			delete(decl.Variables, sub.Name)
		case addrs.LocalValue:
			delete(decl.Locals, sub.Name)
		case addrs.Resource:
			delete(decl.DataResources, sub.String())
		case addrs.ResourceInstance:
			delete(decl.DataResources, sub.Resource.String())
		}
	}
}
