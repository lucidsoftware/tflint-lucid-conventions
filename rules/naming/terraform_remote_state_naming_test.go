package naming

import (
	"testing"

	hcl "github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

var remoteStateNamingConfig string = `
rule "terraform_remote_state_naming" {
  enabled = true
}
`

func Test_TerraformRemoteStateNamingRule(t *testing.T) {
	tests := []struct {
		Name     string
		Content  string
		Expected helper.Issues
	}{
		{
			Name: "standard key with correct name - no issue",
			Content: `
data "terraform_remote_state" "com_preprod_us" {
  backend = "s3"
  config = {
    bucket = "*************-spacelift-states-******"
    key    = "1/com-preprod-us"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "standard spacelift key with spacelift name - no issue",
			Content: `
data "terraform_remote_state" "spacelift" {
  backend = "s3"

  config = {
    bucket = "828136053937-spacelift-states-b436c8"
    key    = "1/spacelift"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "standard key with wrong name - issue",
			Content: `
data "terraform_remote_state" "preprod_us" {
  backend = "s3"
  config = {
    bucket = "*************-spacelift-states-******"
    key    = "1/com-preprod-us"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "preprod_us" does not match the standard convention for key "1/com-preprod-us" (expected "com_preprod_us")`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 43},
					},
				},
			},
		},
		{
			Name: "standard key with multi-segment hyphens - correct name",
			Content: `
data "terraform_remote_state" "services_customer_migration_com_preprod_us" {
  backend = "s3"
  config = {
    bucket = "*************-spacelift-states-******"
    key    = "1/services-customer-migration-com-preprod-us"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "standard key bare 'tags' name - issue",
			Content: `
data "terraform_remote_state" "tags" {
  backend = "s3"
  config = {
    bucket = "*************-spacelift-states-******"
    key    = "1/com-tags"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "tags" does not match the standard convention for key "1/com-tags" (expected "com_tags")`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 37},
					},
				},
			},
		},
		{
			Name: "legacy bare key with legacy_ prefix - no issue",
			Content: `
data "terraform_remote_state" "legacy_bi" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform"
    key    = "tfstate"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "spacelift legacy key with spacelift_bootstrap name - no issue",
			Content: `
data "terraform_remote_state" "spacelift_bootstrap" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform-gov"
    key    = "spacelift"
    region = "us-gov-west-1"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "spacelift legacy key with spacelift name - issue",
			Content: `
data "terraform_remote_state" "spacelift" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform-gov"
    key    = "spacelift"
    region = "us-gov-west-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "spacelift" references legacy key "spacelift" and must start with the prefix "legacy_"`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 42},
					},
				},
			},
		},
		{
			Name: "spacelift legacy key with spacelift_app name - issue",
			Content: `
data "terraform_remote_state" "spacelift_app" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform-gov"
    key    = "spacelift"
    region = "us-gov-west-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "spacelift_app" references legacy key "spacelift" and must start with the prefix "legacy_"`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 46},
					},
				},
			},
		},
		{
			Name: "spacelift legacy key with spacelift_install name - issue",
			Content: `
data "terraform_remote_state" "spacelift_install" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform-gov"
    key    = "spacelift"
    region = "us-gov-west-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "spacelift_install" references legacy key "spacelift" and must start with the prefix "legacy_"`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 50},
					},
				},
			},
		},
		{
			Name: "account legacy key with account name - no issue",
			Content: `
data "terraform_remote_state" "account" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform"
    key    = "account"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "active directory key with hyphens and underscore - no issue",
			Content: `
data "terraform_remote_state" "com_active_directory_product_eng" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform"
    key    = "1/com-active-directory-product_eng"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "standard key with underscores and hyphens - correct name",
			Content: `
data "terraform_remote_state" "example_service_prod" {
  backend = "s3"
  config = {
    key = "2/example_service-prod"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "standard key with underscores and hyphens - wrong name",
			Content: `
data "terraform_remote_state" "example_service" {
  backend = "s3"
  config = {
    key = "2/example_service-prod"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "example_service" does not match the standard convention for key "2/example_service-prod" (expected "example_service_prod")`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 48},
					},
				},
			},
		},
		{
			Name: "bare com_active_directory_product_eng key with matching name - issue",
			Content: `
data "terraform_remote_state" "com_active_directory_product_eng" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform"
    key    = "com_active_directory_product_eng"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "com_active_directory_product_eng" references legacy key "com_active_directory_product_eng" and must start with the prefix "legacy_"`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 65},
					},
				},
			},
		},
		{
			Name: "com_active_directory_product_eng name with another legacy key - issue",
			Content: `
data "terraform_remote_state" "com_active_directory_product_eng" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform"
    key    = "tfstate"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "com_active_directory_product_eng" references legacy key "tfstate" and must start with the prefix "legacy_"`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 65},
					},
				},
			},
		},
		{
			Name: "account name with another legacy key - issue",
			Content: `
data "terraform_remote_state" "account" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform"
    key    = "tfstate"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "account" references legacy key "tfstate" and must start with the prefix "legacy_"`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 40},
					},
				},
			},
		},
		{
			Name: "devcloud key with devcloud_install name - issue",
			Content: `
data "terraform_remote_state" "devcloud_install" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform"
    key    = "devcloud"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "devcloud_install" references legacy key "devcloud" and must start with the prefix "legacy_"`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 49},
					},
				},
			},
		},
		{
			Name: "legacy bare key without legacy_ prefix - issue",
			Content: `
data "terraform_remote_state" "utility_infrastructure" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform"
    key    = "tfstate"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "utility_infrastructure" references legacy key "tfstate" and must start with the prefix "legacy_"`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 55},
					},
				},
			},
		},
		{
			Name: "legacy key with hyphens but no leading digit - needs legacy_ prefix",
			Content: `
data "terraform_remote_state" "gov_production" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform-gov"
    key    = "lucid-gov-production-global"
    region = "us-gov-west-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "gov_production" references legacy key "lucid-gov-production-global" and must start with the prefix "legacy_"`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 2, Column: 1},
						End:      hcl.Pos{Line: 2, Column: 47},
					},
				},
			},
		},
		{
			Name: "dynamic key with var interpolation - skipped (no issue)",
			Content: `
variable "account_name" {
  type = string
}

data "terraform_remote_state" "account" {
  backend = "s3"
  config = {
    bucket = "*************-spacelift-states-******"
    key    = "1/dev-${var.account_name}-account"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "other data source type - not affected",
			Content: `
data "aws_caller_identity" "preprod_us" {}`,
			Expected: helper.Issues{},
		},
		{
			// Regression: data sources with nested blocks (e.g. statement {})
			// must not trip the rule's schema. The rule should silently ignore
			// any data block that isn't a terraform_remote_state.
			Name: "data source with nested blocks - not affected",
			Content: `
data "aws_iam_policy_document" "example" {
  statement {
    actions   = ["s3:GetObject"]
    resources = ["arn:aws:s3:::example/*"]
    principals {
      type        = "AWS"
      identifiers = ["*"]
    }
  }
  statement {
    actions = ["s3:PutObject"]
  }
}

data "terraform_remote_state" "com_preprod_us" {
  backend = "s3"
  config = {
    bucket = "*************-spacelift-states-******"
    key    = "1/com-preprod-us"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{},
		},
		{
			Name: "multiple blocks - mixed correctness",
			Content: `
data "terraform_remote_state" "com_preprod_us" {
  backend = "s3"
  config = {
    bucket = "*************-spacelift-states-******"
    key    = "1/com-preprod-us"
    region = "us-east-1"
  }
}

data "terraform_remote_state" "tags" {
  backend = "s3"
  config = {
    bucket = "*************-spacelift-states-******"
    key    = "1/com-tags"
    region = "us-east-1"
  }
}

data "terraform_remote_state" "legacy_bi" {
  backend = "s3"
  config = {
    bucket = "lucid-terraform"
    key    = "tfstate"
    region = "us-east-1"
  }
}`,
			Expected: helper.Issues{
				{
					Rule:    &TerraformRemoteStateNamingRule{},
					Message: `local name "tags" does not match the standard convention for key "1/com-tags" (expected "com_tags")`,
					Range: hcl.Range{
						Filename: "resource.tf",
						Start:    hcl.Pos{Line: 11, Column: 1},
						End:      hcl.Pos{Line: 11, Column: 37},
					},
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			rule := &TerraformRemoteStateNamingRule{}

			runner := helper.TestRunner(t, map[string]string{
				"resource.tf": test.Content,
				".tflint.hcl": remoteStateNamingConfig,
			})

			if err := rule.Check(runner); err != nil {
				t.Fatalf("Unexpected error occurred: %s", err)
			}

			helper.AssertIssues(t, test.Expected, runner.Issues)
		})
	}
}
