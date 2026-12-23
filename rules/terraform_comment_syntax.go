package rules

import (
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/terraform-linters/tflint-ruleset-terraform/project"
)

// TerraformCommentSyntaxRule checks whether comments use the preferred syntax
type TerraformCommentSyntaxRule struct {
	tflint.DefaultRule
}

// NewTerraformCommentSyntaxRule returns a new rule
func NewTerraformCommentSyntaxRule() *TerraformCommentSyntaxRule {
	return &TerraformCommentSyntaxRule{}
}

// Name returns the rule name
func (r *TerraformCommentSyntaxRule) Name() string {
	return "terraform_comment_syntax"
}

// Enabled returns whether the rule is enabled by default
func (r *TerraformCommentSyntaxRule) Enabled() bool {
	return true
}

// Severity returns the rule severity
func (r *TerraformCommentSyntaxRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule reference link
func (r *TerraformCommentSyntaxRule) Link() string {
	return project.ReferenceLink(r.Name())
}

// Check checks whether single line comments is used
func (r *TerraformCommentSyntaxRule) Check(runner tflint.Runner) error {
	path, err := runner.GetModulePath()
	if err != nil {
		return err
	}
	if !path.IsRoot() {
		// This rule does not evaluate child modules.
		return nil
	}

	files, err := runner.GetFiles()
	if err != nil {
		return err
	}
	for name, file := range files {
		if err := r.checkComments(runner, name, file); err != nil {
			return err
		}
	}

	return nil
}

func (r *TerraformCommentSyntaxRule) checkComments(runner tflint.Runner, filename string, file *hcl.File) error {
	if strings.HasSuffix(filename, ".json") {
		return nil
	}

	tokens, diags := hclsyntax.LexConfig(file.Bytes, filename, hcl.InitialPos)
	if diags.HasErrors() {
		return diags
	}

	for i, token := range tokens {
		if token.Type != hclsyntax.TokenComment || token.Bytes[0] == '#' {
			continue
		}

		// The last token is always TokenEOF, so a comment is always followed by another token
		next := tokens[i+1].Type
		endsLine := next == hclsyntax.TokenNewline || next == hclsyntax.TokenEOF

		if err := r.emitCommentIssue(runner, filename, token, endsLine); err != nil {
			return err
		}
	}

	return nil
}

func (r *TerraformCommentSyntaxRule) emitCommentIssue(runner tflint.Runner, filename string, token hclsyntax.Token, endsLine bool) error {
	const message = "Comments should begin with #"

	// // style comments: replace // with #
	if token.Bytes[1] == '/' {
		return runner.EmitIssueWithFix(r, message, token.Range, func(f tflint.Fixer) error {
			return f.ReplaceText(f.RangeTo("//", filename, token.Range.Start), "#")
		})
	}

	// /* */ style comments
	comment := string(token.Bytes)

	// Ignore single-line /* */ comments - they may be intentional
	// inline comments within expressions (e.g., x = 1 /* comment */ + 2)
	if !strings.Contains(comment, "\n") {
		return nil
	}

	return runner.EmitIssueWithFix(r, message, token.Range, func(f tflint.Fixer) error {
		// Code following the comment on the same line would be commented out
		if !endsLine {
			return tflint.ErrFixNotSupported
		}
		return f.ReplaceText(token.Range, convertBlockComment(comment))
	})
}

func convertBlockComment(comment string) string {
	comment = strings.TrimPrefix(comment, "/*")
	comment = strings.TrimSuffix(comment, "*/")
	lines := strings.Split(comment, "\n")
	for i, line := range lines {
		lines[i] = "#" + line
	}
	return strings.Join(lines, "\n")
}
