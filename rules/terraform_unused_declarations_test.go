package rules

import (
	"testing"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func Test_TerraformUnusedDeclarationsRule(t *testing.T) {
	cases := []struct {
		Name     string
		Content  string
		JSON     bool
		Expected helper.Issues
		Fixed    string
	}{
		{
			Name: "unused variable",
			Content: `
variable "not_used" {}
variable "used" {}
output "u" { value = var.used }
`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `variable "not_used" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 20},
					},
				},
			},
			Fixed: `
variable "used" {}
output "u" { value = var.used }
`,
		},
		{
			Name: "unused data source",
			Content: `
data "null_data_source" "not_used" {}
data "null_data_source" "used" {}
output "u" { value = data.null_data_source.used }
`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `data "null_data_source" "not_used" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 35},
					},
				},
			},
			Fixed: `
data "null_data_source" "used" {}
output "u" { value = data.null_data_source.used }
`,
		},
		{
			Name: "unused ephemeral resource",
			Content: `
ephemeral "random_password" "not_used" {}
ephemeral "random_password" "used" {}
provider "postgresql" {
  password = ephemeral.random_password.used.result
}
`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `ephemeral "random_password" "not_used" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 39},
					},
				},
			},
			Fixed: `
ephemeral "random_password" "used" {}
provider "postgresql" {
  password = ephemeral.random_password.used.result
}
`,
		},
		{
			Name: "ephemeral resources used by index and in depends_on",
			Content: `
ephemeral "random_password" "counted" {
  count = 1
}
ephemeral "random_password" "dependency" {}
provider "postgresql" {
  password = ephemeral.random_password.counted[0].result
}
resource "null_resource" "n" {
  depends_on = [ephemeral.random_password.dependency]
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "unused local source",
			Content: `
locals {
  not_used = ""
  used = ""
}
output "u" { value = local.used }
`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `local.not_used is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf",
						Start:    hcl.Pos{Line: 3, Column: 3},
						End:      hcl.Pos{Line: 3, Column: 16},
					},
				},
			},
			Fixed: `
locals {
  used = ""
}
output "u" { value = local.used }
`,
		},
		{
			Name: "variable used in resource",
			Content: `
variable "used" {}
resource "null_resource" "n" {
  triggers = {
    u = var.used
  }
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "variable used in module",
			Content: `
variable "used" {}
module "m" {
  source = "./module"
  u = var.used
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "variable used in module",
			Content: `
variable "used" {}
module "m" {
  source = "./module"
  u = var.used
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "local used in module",
			Content: `
locals { used = "used" }
module "m" {
  source = "./module"
  u = local.used
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "variable used in provider",
			Content: `
variable "aws_region" {}
provider "aws" {
  region = var.aws_region
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "meta-arguments",
			Content: `
variable "used" {}
resource "null_resource" "n" {
  triggers = {
    u = var.used
  }

  lifecycle {
    ignore_changes = [triggers]
  }
  providers = {
    null = null
  }
  depends_on = [aws_instance.foo]
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "additional traversal",
			Content: `
variable "v" {
  type = object({ foo = string })
}
output "v" {
  value = var.v.foo
}
data "terraform_remote_state" "d" {}
output "d" {
  value = data.terraform_remote_state.d.outputs.foo
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "variable used in validation block",
			Content: `
variable "unused" {
  validation {
    condition     = var.unused != ""
    error_message = "variable should be empty string. got: ${var.unused}"
  }
}
`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `variable "unused" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 18},
					},
				},
			},
			Fixed: `
`,
		},
		{
			Name: "unused scoped data source",
			Content: `
check "unused" {
  data "null_data_source" "unused" {}
}
`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `data "null_data_source" "unused" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf",
						Start:    hcl.Pos{Line: 3, Column: 3},
						End:      hcl.Pos{Line: 3, Column: 35},
					},
				},
			},
			Fixed: `
check "unused" {
}
`,
		},
		{
			Name: "json",
			JSON: true,
			Content: `
{
  "resource": {
    "foo": {
      "bar": {
        "nested": [{
          "${var.again}": []
        }]
      }
    }
  },
  "variable": {
    "again": {}
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "json with unused variable",
			JSON: true,
			Content: `
{
  "variable": {
    "again": {}
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `variable "again" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf.json",
						Start:    hcl.Pos{Line: 4, Column: 14},
						End:      hcl.Pos{Line: 4, Column: 15},
					},
				},
			},
		},
		{
			Name: "unused provider alias",
			Content: `
provider "azurerm" {
  features {}
  alias           = "test_123"
  subscription_id = ""
}
`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `provider "azurerm" with alias "test_123" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 19},
					},
				},
			},
			Fixed: `
`,
		},
		{
			Name: "used provider alias in resource",
			Content: `
provider "azurerm" {
  features {}
  alias           = "test_123"
  subscription_id = ""
}

resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
  provider = azurerm.test_123
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "used provider alias in data source",
			Content: `
provider "aws" {
  alias  = "west"
  region = "us-west-2"
}

data "aws_ami" "example" {
  provider    = aws.west
  most_recent = true
}

output "ami" {
  value = data.aws_ami.example.id
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "used provider alias in module",
			Content: `
provider "aws" {
  alias  = "west"
  region = "us-west-2"
}

module "example" {
  source = "./module"
  providers = {
    aws = aws.west
  }
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "used provider alias in check data source",
			Content: `
provider "aws" {
  alias  = "west"
  region = "us-west-2"
}

check "health" {
  data "aws_s3_bucket" "example" {
    provider = aws.west
    bucket   = "my-bucket"
  }
}

output "bucket" {
  value = data.aws_s3_bucket.example.arn
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "provider without alias is not checked",
			Content: `
provider "aws" {
  region = "us-east-1"
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "multiple provider aliases used in module providers map",
			Content: `
provider "aws" {
  alias  = "east"
  region = "us-east-1"
}

provider "aws" {
  alias  = "west"
  region = "us-west-2"
}

module "example" {
  source = "./module"
  providers = {
    aws.primary   = aws.east
    aws.secondary = aws.west
  }
}
`,
			Expected: helper.Issues{},
		},
		{
			Name: "multiple provider aliases, one unused",
			Content: `
provider "aws" {
  alias  = "east"
  region = "us-east-1"
}

provider "aws" {
  alias  = "west"
  region = "us-west-2"
}

resource "aws_instance" "example" {
  provider = aws.west
  ami      = "ami-12345"
}
`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `provider "aws" with alias "east" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 15},
					},
				},
			},
			Fixed: `

provider "aws" {
  alias  = "west"
  region = "us-west-2"
}

resource "aws_instance" "example" {
  provider = aws.west
  ami      = "ami-12345"
}
`,
		},
		{
			Name: "json with unused provider alias",
			JSON: true,
			Content: `
{
  "provider": {
    "aws": [{
      "alias": "west",
      "region": "us-west-2"
    }]
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `provider "aws" with alias "west" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf.json",
						Start:    hcl.Pos{Line: 4, Column: 12},
						End:      hcl.Pos{Line: 4, Column: 13},
					},
				},
			},
		},
		{
			Name: "json with used provider alias in resource",
			JSON: true,
			Content: `
{
  "provider": {
    "aws": [{
      "alias": "west",
      "region": "us-west-2"
    }]
  },
  "resource": {
    "aws_instance": {
      "example": {
        "provider": "aws.west",
        "ami": "ami-12345"
      }
    }
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "json with used provider alias in action",
			JSON: true,
			Content: `
{
  "provider": {
    "aws": [{
      "alias": "west",
      "region": "us-west-2"
    }]
  },
  "action": {
    "aws_lambda_invoke": {
      "example": {
        "provider": "aws.west",
        "config": {
          "function_name": "example",
          "payload": "{}"
        }
      }
    }
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "json with used provider alias in ephemeral resource",
			JSON: true,
			Content: `
{
  "provider": {
    "aws": [{
      "alias": "west",
      "region": "us-west-2"
    }],
    "postgresql": {
      "password": "${ephemeral.aws_secretsmanager_secret_version.example.secret_string}"
    }
  },
  "ephemeral": {
    "aws_secretsmanager_secret_version": {
      "example": {
        "provider": "aws.west",
        "secret_id": "example"
      }
    }
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "json with used provider alias in data source",
			JSON: true,
			Content: `
{
  "provider": {
    "aws": [{
      "alias": "west",
      "region": "us-west-2"
    }]
  },
  "data": {
    "aws_ami": {
      "example": {
        "provider": "aws.west",
        "most_recent": true
      }
    }
  },
  "output": {
    "ami": {
      "value": "${data.aws_ami.example.id}"
    }
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "json with used provider alias in module",
			JSON: true,
			Content: `
{
  "provider": {
    "aws": [{
      "alias": "west",
      "region": "us-west-2"
    }]
  },
  "module": {
    "example": {
      "source": "./module",
      "providers": {
        "aws": "aws.west"
      }
    }
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "json with multiple provider aliases one unused",
			JSON: true,
			Content: `
{
  "provider": {
    "aws": [
      {
        "alias": "east",
        "region": "us-east-1"
      },
      {
        "alias": "west",
        "region": "us-west-2"
      }
    ]
  },
  "resource": {
    "aws_instance": {
      "example": {
        "provider": "aws.west",
        "ami": "ami-12345"
      }
    }
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    NewTerraformUnusedDeclarationsRule(),
					Message: `provider "aws" with alias "east" is declared but not used`,
					Range: hcl.Range{
						Filename: "config.tf.json",
						Start:    hcl.Pos{Line: 4, Column: 12},
						End:      hcl.Pos{Line: 4, Column: 13},
					},
				},
			},
		},
		{
			Name: "including traversal index in expression",
			Content: `
locals {
  data = { for item in setproduct(
    [true],
    ["foo", "bar"]
  ) : item[1] => { foo = item[0], bar = item[1] }
  }
}

resource "null_resource" "example" {
  count = local.data["foo"].foo ? 1 : 0
}`,
			Expected: helper.Issues{},
		},
	}

	rule := NewTerraformUnusedDeclarationsRule()

	for _, tc := range cases {
		filename := "config.tf"
		if tc.JSON {
			filename += ".json"
		}

		t.Run(tc.Name, func(t *testing.T) {
			runner := testRunner(t, map[string]string{filename: tc.Content})

			if err := rule.Check(runner); err != nil {
				t.Fatalf("Unexpected error occurred: %s", err)
			}

			helperRunner := runner.Runner.(*helper.Runner)

			helper.AssertIssues(t, tc.Expected, helperRunner.Issues)
			want := map[string]string{}
			if tc.Fixed != "" {
				want[filename] = tc.Fixed
			}
			helper.AssertChanges(t, want, helperRunner.Changes())
		})
	}
}
