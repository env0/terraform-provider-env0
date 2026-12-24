package env0

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/env0/terraform-provider-env0/client/http"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestUnitOrganizationPolicyResource(t *testing.T) {
	t.Parallel()

	resourceType := "env0_organization_policy"
	resourceName := "test"
	organizationId := "org"
	accessor := resourceAccessor(resourceType, resourceName)

	defaultOrganization := client.Organization{
		Id:   organizationId,
		Name: "name",
	}

	organization := client.Organization{
		Id:                                  organizationId,
		Name:                                "name",
		MaxTtl:                              new("4-d"),
		DefaultTtl:                          new("13-h"),
		DoNotReportSkippedStatusChecks:      false,
		DoNotConsiderMergeCommitsForPrPlans: true,
		EnableOidc:                          false,
		EnforcePrCommenterPermissions:       false,
		AllowMergeableBypassForPrApply:      false,
	}

	organizationUpdated := client.Organization{
		Id:                                  organizationId,
		Name:                                "name",
		DefaultTtl:                          new("2-M"),
		DoNotReportSkippedStatusChecks:      true,
		DoNotConsiderMergeCommitsForPrPlans: false,
		EnableOidc:                          true,
		EnforcePrCommenterPermissions:       true,
		AllowMergeableBypassForPrApply:      true,
	}

	t.Run("Success", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"max_ttl":     *organization.MaxTtl,
						"default_ttl": *organization.DefaultTtl,
						"do_not_consider_merge_commits_for_pr_plans": organization.DoNotConsiderMergeCommitsForPrPlans,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", organization.Id),
						resource.TestCheckResourceAttr(accessor, "max_ttl", *organization.MaxTtl),
						resource.TestCheckResourceAttr(accessor, "default_ttl", *organization.DefaultTtl),
						resource.TestCheckResourceAttr(accessor, "do_not_report_skipped_status_checks", strconv.FormatBool(organization.DoNotReportSkippedStatusChecks)),
						resource.TestCheckResourceAttr(accessor, "do_not_consider_merge_commits_for_pr_plans", strconv.FormatBool(organization.DoNotConsiderMergeCommitsForPrPlans)),
						resource.TestCheckResourceAttr(accessor, "enable_oidc", strconv.FormatBool(organization.EnableOidc)),
						resource.TestCheckResourceAttr(accessor, "enforce_pr_commenter_permissions", strconv.FormatBool(organization.EnforcePrCommenterPermissions)),
						resource.TestCheckResourceAttr(accessor, "allow_mergeable_bypass_for_pr_apply", strconv.FormatBool(organization.AllowMergeableBypassForPrApply)),
					),
				},
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"default_ttl":                         *organizationUpdated.DefaultTtl,
						"do_not_report_skipped_status_checks": organizationUpdated.DoNotReportSkippedStatusChecks,
						"enable_oidc":                         organizationUpdated.EnableOidc,
						"enforce_pr_commenter_permissions":    organizationUpdated.EnforcePrCommenterPermissions,
						"allow_mergeable_bypass_for_pr_apply": organizationUpdated.AllowMergeableBypassForPrApply,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", organization.Id),
						resource.TestCheckResourceAttr(accessor, "default_ttl", *organizationUpdated.DefaultTtl),
						resource.TestCheckResourceAttr(accessor, "do_not_report_skipped_status_checks", strconv.FormatBool(organizationUpdated.DoNotReportSkippedStatusChecks)),
						resource.TestCheckResourceAttr(accessor, "do_not_consider_merge_commits_for_pr_plans", strconv.FormatBool(organizationUpdated.DoNotConsiderMergeCommitsForPrPlans)),
						resource.TestCheckResourceAttr(accessor, "enable_oidc", strconv.FormatBool(organizationUpdated.EnableOidc)),
						resource.TestCheckResourceAttr(accessor, "enforce_pr_commenter_permissions", strconv.FormatBool(organizationUpdated.EnforcePrCommenterPermissions)),
						resource.TestCheckResourceAttr(accessor, "allow_mergeable_bypass_for_pr_apply", strconv.FormatBool(organizationUpdated.AllowMergeableBypassForPrApply)),
					),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				mock.EXPECT().OrganizationPolicyUpdate(client.OrganizationPolicyUpdatePayload{
					MaxTtl:                              organization.MaxTtl,
					DefaultTtl:                          organization.DefaultTtl,
					DoNotConsiderMergeCommitsForPrPlans: &organization.DoNotConsiderMergeCommitsForPrPlans,
					DoNotReportSkippedStatusChecks:      new(false),
					EnableOidc:                          new(false),
					EnforcePrCommenterPermissions:       new(false),
					AllowMergeableBypassForPrApply:      new(false),
				}).Times(1).Return(&organization, nil),
				mock.EXPECT().Organization().Times(2).Return(organization, nil),
				mock.EXPECT().OrganizationPolicyUpdate(client.OrganizationPolicyUpdatePayload{
					DefaultTtl:                          organizationUpdated.DefaultTtl,
					DoNotReportSkippedStatusChecks:      &organizationUpdated.DoNotReportSkippedStatusChecks,
					EnableOidc:                          &organizationUpdated.EnableOidc,
					EnforcePrCommenterPermissions:       &organizationUpdated.EnforcePrCommenterPermissions,
					AllowMergeableBypassForPrApply:      &organizationUpdated.AllowMergeableBypassForPrApply,
					DoNotConsiderMergeCommitsForPrPlans: new(false),
					MaxTtl:                              new(""),
				}).Times(1).Return(&organizationUpdated, nil),
				mock.EXPECT().Organization().Times(1).Return(organizationUpdated, nil),
				mock.EXPECT().OrganizationPolicyUpdate(client.OrganizationPolicyUpdatePayload{
					DoNotReportSkippedStatusChecks:      new(false),
					DoNotConsiderMergeCommitsForPrPlans: new(false),
					EnableOidc:                          new(false),
					AllowMergeableBypassForPrApply:      new(false),
				}).Times(1).Return(&defaultOrganization, nil),
			)
		})
	})

	t.Run("Require destroy environment permission", func(t *testing.T) {
		organizationRequiringDestroyPermission := client.Organization{
			Id:                                  organizationId,
			Name:                                "name",
			RequireDestroyEnvironmentPermission: true,
		}

		organizationWithOidc := organizationRequiringDestroyPermission
		organizationWithOidc.EnableOidc = true

		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"require_destroy_environment_permission": true,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", organizationId),
						resource.TestCheckResourceAttr(accessor, "require_destroy_environment_permission", "true"),
					),
				},
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"enable_oidc": true,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "enable_oidc", "true"),
						resource.TestCheckResourceAttr(accessor, "require_destroy_environment_permission", "true"),
					),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				mock.EXPECT().OrganizationPolicyUpdate(client.OrganizationPolicyUpdatePayload{
					DoNotReportSkippedStatusChecks:      new(false),
					DoNotConsiderMergeCommitsForPrPlans: new(false),
					EnableOidc:                          new(false),
					EnforcePrCommenterPermissions:       new(false),
					AllowMergeableBypassForPrApply:      new(false),
					RequireDestroyEnvironmentPermission: new(true),
				}).Times(1).Return(&organizationRequiringDestroyPermission, nil),
				mock.EXPECT().Organization().Times(2).Return(organizationRequiringDestroyPermission, nil),
				mock.EXPECT().OrganizationPolicyUpdate(client.OrganizationPolicyUpdatePayload{
					MaxTtl:                              new(""),
					DefaultTtl:                          new(""),
					DoNotReportSkippedStatusChecks:      new(false),
					DoNotConsiderMergeCommitsForPrPlans: new(false),
					EnableOidc:                          new(true),
					EnforcePrCommenterPermissions:       new(false),
					AllowMergeableBypassForPrApply:      new(false),
				}).Times(1).Return(&organizationWithOidc, nil),
				mock.EXPECT().Organization().Times(1).Return(organizationWithOidc, nil),
				mock.EXPECT().OrganizationPolicyUpdate(client.OrganizationPolicyUpdatePayload{
					DoNotReportSkippedStatusChecks:      new(false),
					DoNotConsiderMergeCommitsForPrPlans: new(false),
					EnableOidc:                          new(false),
					AllowMergeableBypassForPrApply:      new(false),
				}).Times(1).Return(&defaultOrganization, nil),
			)
		})
	})

	t.Run("Create Failure - max smaller than default", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"max_ttl":     "23-h",
						"default_ttl": "1-d",
					}),
					ExpectError: regexp.MustCompile("default ttl must not be larger than max ttl"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {})
	})

	t.Run("Create/Update Failure", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"max_ttl":     *organization.MaxTtl,
						"default_ttl": *organization.DefaultTtl,
						"do_not_consider_merge_commits_for_pr_plans": organization.DoNotConsiderMergeCommitsForPrPlans,
					}),
					ExpectError: regexp.MustCompile("could not update organization policy: error"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationPolicyUpdate(client.OrganizationPolicyUpdatePayload{
				MaxTtl:                              organization.MaxTtl,
				DefaultTtl:                          organization.DefaultTtl,
				DoNotConsiderMergeCommitsForPrPlans: &organization.DoNotConsiderMergeCommitsForPrPlans,
				DoNotReportSkippedStatusChecks:      new(false),
				EnableOidc:                          new(false),
				EnforcePrCommenterPermissions:       new(false),
				AllowMergeableBypassForPrApply:      new(false),
			}).Times(1).Return(nil, errors.New("error"))
		})
	})
}

func TestUnitOrganizationPolicyIpAllowlist(t *testing.T) {
	t.Parallel()

	accessor := resourceAccessor("env0_organization_policy", "test")

	config := func(body string) string {
		return `resource "env0_organization_policy" "test" {` + "\n" + body + "\n}"
	}

	officeRule := client.IpAllowlistRule{Type: "subnet", Network: "198.51.100.0", Prefix: new(24), Family: "ipv4", Description: "Office"}
	denyRule := client.IpAllowlistRule{Type: "range", Start: "198.51.100.40", End: "198.51.100.60", Family: "ipv4", Action: "deny"}
	otherRule := client.IpAllowlistRule{Type: "address", Address: "2001:db8::1", Family: "ipv6"}

	blocks := config(`
	ip_allowlist {
		entry       = "198.51.100.0/24"
		description = "Office"
	}
	ip_allowlist {
		entry  = "198.51.100.40-198.51.100.60"
		action = "deny"
	}`)

	listSyntax := config(`
	ip_allowlist = [
		{ entry = "198.51.100.0/24", action = "allow", description = "Office" },
		{ entry = "198.51.100.40-198.51.100.60", action = "deny", description = "" },
	]`)

	organization := func(rules ...client.IpAllowlistRule) client.Organization {
		return client.Organization{Id: "org", IpAllowlist: rules}
	}

	// The set's order in a payload is its hash order, so the rules are compared without order.
	type payloadCheck struct {
		sent  bool
		rules []client.IpAllowlistRule
	}

	notSent := payloadCheck{}
	sends := func(rules ...client.IpAllowlistRule) payloadCheck {
		return payloadCheck{sent: true, rules: rules}
	}

	// expectSaves answers each create or update with the organization's saved list and records the payloads.
	expectSaves := func(mock *client.MockApiClientInterface, saved *client.Organization, payloads *[]client.OrganizationPolicyUpdatePayload) {
		mock.EXPECT().OrganizationPolicyUpdate(gomock.Any()).AnyTimes().DoAndReturn(func(payload client.OrganizationPolicyUpdatePayload) (*client.Organization, error) {
			*payloads = append(*payloads, payload)

			if payload.IpAllowlist != nil {
				saved.IpAllowlist = payload.IpAllowlist
			}

			if payload.EnableOidc != nil {
				saved.EnableOidc = *payload.EnableOidc
			}

			result := *saved

			return &result, nil
		})
		mock.EXPECT().Organization().AnyTimes().DoAndReturn(func() (client.Organization, error) {
			return *saved, nil
		})
		mock.EXPECT().OrganizationIpAccessCheck(gomock.Any()).AnyTimes().Return(&client.OrganizationIpAccessCheck{Allowed: true}, nil)
	}

	// The last payload is the destroy's, which never carries the list.
	assertPayloads := func(t *testing.T, payloads []client.OrganizationPolicyUpdatePayload, expected ...payloadCheck) {
		t.Helper()

		expected = append(expected, notSent)
		require.Len(t, payloads, len(expected))

		for i, check := range expected {
			if !check.sent {
				assert.Nil(t, payloads[i].IpAllowlist, "payload %d", i)

				continue
			}

			assert.NotNil(t, payloads[i].IpAllowlist, "payload %d", i)
			assert.ElementsMatch(t, check.rules, payloads[i].IpAllowlist, "payload %d", i)
		}
	}

	run := func(t *testing.T, saved client.Organization, steps []resource.TestStep, expected ...payloadCheck) {
		t.Helper()

		var payloads []client.OrganizationPolicyUpdatePayload

		runUnitTest(t, resource.TestCase{Steps: steps}, func(mock *client.MockApiClientInterface) {
			expectSaves(mock, &saved, &payloads)
		})

		assertPayloads(t, payloads, expected...)
	}

	ruleCheck := func(entry string, action string, description string) resource.TestCheckFunc {
		return resource.TestCheckTypeSetElemNestedAttrs(accessor, "ip_allowlist.*", map[string]string{
			"entry":       entry,
			"action":      action,
			"description": description,
		})
	}

	count := func(n int) resource.TestCheckFunc {
		return resource.TestCheckResourceAttr(accessor, "ip_allowlist.#", strconv.Itoa(n))
	}

	t.Run("Allow and deny rules in both syntaxes", func(t *testing.T) {
		check := resource.ComposeAggregateTestCheckFunc(
			count(2),
			ruleCheck("198.51.100.0/24", "allow", "Office"),
			ruleCheck("198.51.100.40-198.51.100.60", "deny", ""),
		)

		run(t, organization(), []resource.TestStep{
			{Config: blocks, Check: check},
			{Config: listSyntax, Check: check},
		}, sends(officeRule, denyRule))
	})

	t.Run("Order of the API response does not matter", func(t *testing.T) {
		saved := organization()

		var payloads []client.OrganizationPolicyUpdatePayload

		testCase := resource.TestCase{Steps: []resource.TestStep{
			{Config: blocks},
			{PreConfig: func() { slices.Reverse(saved.IpAllowlist) }, Config: blocks, PlanOnly: true},
		}}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			expectSaves(mock, &saved, &payloads)
		})
	})

	t.Run("A changed rule sends the full list, another change sends none", func(t *testing.T) {
		changed := officeRule
		changed.Description = "New office"

		changedConfig := func(extra string) string {
			return config(extra + `
			ip_allowlist {
				entry       = "198.51.100.0/24"
				description = "New office"
			}
			ip_allowlist {
				entry  = "198.51.100.40-198.51.100.60"
				action = "deny"
			}`)
		}

		run(t, organization(), []resource.TestStep{
			{Config: blocks},
			{Config: changedConfig(""), Check: ruleCheck("198.51.100.0/24", "allow", "New office")},
			{Config: changedConfig("enable_oidc = true"), Check: count(2)},
		}, sends(officeRule, denyRule), sends(changed, denyRule), notSent)
	})

	t.Run("Omitted keeps the list", func(t *testing.T) {
		run(t, organization(otherRule), []resource.TestStep{
			{Config: config(""), Check: resource.ComposeAggregateTestCheckFunc(count(1), ruleCheck("2001:db8::1", "allow", ""))},
			{Config: config("enable_oidc = true"), Check: count(1)},
		}, notSent, notSent)
	})

	t.Run("Removed blocks keep the list", func(t *testing.T) {
		run(t, organization(), []resource.TestStep{
			{Config: blocks},
			{Config: config("enable_oidc = true"), Check: count(2)},
		}, sends(officeRule, denyRule), notSent)
	})

	t.Run("Empty list clears on create", func(t *testing.T) {
		run(t, organization(otherRule), []resource.TestStep{
			{Config: config("ip_allowlist = []"), Check: count(0)},
		}, sends())
	})

	t.Run("Empty list clears on update", func(t *testing.T) {
		run(t, organization(), []resource.TestStep{
			{Config: blocks},
			{Config: config("ip_allowlist = []"), Check: count(0)},
		}, sends(officeRule, denyRule), sends())
	})

	t.Run("A rule added outside Terraform is drift", func(t *testing.T) {
		saved := organization()

		var payloads []client.OrganizationPolicyUpdatePayload

		testCase := resource.TestCase{Steps: []resource.TestStep{
			{Config: blocks},
			{
				PreConfig:          func() { saved.IpAllowlist = append(saved.IpAllowlist, otherRule) },
				Config:             blocks,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{Config: blocks, Check: count(2)},
		}}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			expectSaves(mock, &saved, &payloads)
		})

		assertPayloads(t, payloads, sends(officeRule, denyRule), sends(officeRule, denyRule))
	})

	t.Run("API error", func(t *testing.T) {
		testCase := resource.TestCase{Steps: []resource.TestStep{
			{Config: blocks, ExpectError: regexp.MustCompile("could not update organization policy: error")},
		}}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationIpAccessCheck(gomock.Any()).AnyTimes().Return(&client.OrganizationIpAccessCheck{Allowed: true}, nil)
			mock.EXPECT().OrganizationPolicyUpdate(gomock.Any()).Times(1).Return(nil, errors.New("error"))
		})
	})

	t.Run("A refused IP does not block the apply", func(t *testing.T) {
		saved := organization()

		var payloads []client.OrganizationPolicyUpdatePayload

		testCase := resource.TestCase{Steps: []resource.TestStep{{Config: blocks, Check: count(2)}}}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationIpAccessCheck(gomock.Any()).MinTimes(1).Return(&client.OrganizationIpAccessCheck{Ip: "203.0.113.7"}, nil)
			expectSaves(mock, &saved, &payloads)
		})
	})

	tooManyRules := make([]string, 0, 301)
	for i := range 301 {
		tooManyRules = append(tooManyRules, fmt.Sprintf(`{ entry = "10.0.%d.%d", action = "allow", description = "" }`, i/250, i%250))
	}

	for name, invalid := range map[string]struct {
		body  string
		error string
	}{
		"Bad entry":        {`ip_allowlist { entry = "nope" }`, "invalid ip_allowlist entry 'nope'"},
		"Bad action":       {"ip_allowlist {\n entry = \"198.51.100.7\"\n action = \"block\"\n }", "'block' must be one of: allow, deny"},
		"Long description": {"ip_allowlist {\n entry = \"198.51.100.7\"\n description = \"" + strings.Repeat("é", 256) + "\"\n }", "description must be at most 255 characters"},
		"Too many rules":   {"ip_allowlist = [" + strings.Join(tooManyRules, ",") + "]", "Too many list items|at most 300|supports 300 item"},
	} {
		t.Run(name, func(t *testing.T) {
			testCase := resource.TestCase{Steps: []resource.TestStep{
				{Config: config(invalid.body), ExpectError: regexp.MustCompile(invalid.error)},
			}}

			runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
				mock.EXPECT().OrganizationIpAccessCheck(gomock.Any()).AnyTimes().Return(&client.OrganizationIpAccessCheck{Allowed: true}, nil)
			})
		})
	}

	t.Run("A multi-byte description is counted in characters", func(t *testing.T) {
		description := strings.Repeat("é", 255)
		rule := client.IpAllowlistRule{Type: "address", Address: "198.51.100.7", Family: "ipv4", Description: description}

		run(t, organization(), []resource.TestStep{
			{Config: config("ip_allowlist {\n entry = \"198.51.100.7\"\n description = \"" + description + "\"\n }"), Check: count(1)},
		}, sends(rule))
	})
}

func TestUnitIpAllowlistLockoutWarning(t *testing.T) {
	t.Parallel()

	block := func(entry cty.Value, action cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"entry": entry, "action": action, "description": cty.NullVal(cty.String)})
	}
	blockType := block(cty.StringVal(""), cty.StringVal("")).Type()
	list := cty.SetVal([]cty.Value{block(cty.StringVal("198.51.100.7"), cty.StringVal("deny"))})
	rules := []client.IpAllowlistRule{{Type: "address", Address: "198.51.100.7", Family: "ipv4", Action: "deny"}}

	warn := func(t *testing.T, value cty.Value, mockFunc func(mock *client.MockApiClientInterface)) diag.Diagnostics {
		t.Helper()

		mock := client.NewMockApiClientInterface(gomock.NewController(t))
		if mockFunc != nil {
			mockFunc(mock)
		}

		return ipAllowlistLockoutWarning(t.Context(), mock, value)
	}

	t.Run("Refused", func(t *testing.T) {
		diags := warn(t, list, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationIpAccessCheck(rules).Times(1).Return(&client.OrganizationIpAccessCheck{Ip: "203.0.113.7"}, nil)
		})

		require.Len(t, diags, 1)
		assert.Equal(t, diag.Warning, diags[0].Severity)
		assert.Contains(t, diags[0].Summary, "203.0.113.7")
		assert.Equal(t, cty.GetAttrPath("ip_allowlist"), diags[0].AttributePath)
	})

	t.Run("Allowed", func(t *testing.T) {
		assert.Empty(t, warn(t, list, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationIpAccessCheck(rules).Times(1).Return(&client.OrganizationIpAccessCheck{Allowed: true}, nil)
		}))
	})

	assertNotChecked := func(t *testing.T, diags diag.Diagnostics, reason string) {
		t.Helper()

		require.Len(t, diags, 1)
		assert.Equal(t, diag.Warning, diags[0].Severity)
		assert.Contains(t, diags[0].Summary, "Could not check")
		assert.Contains(t, diags[0].Detail, reason)
		assert.Equal(t, cty.GetAttrPath("ip_allowlist"), diags[0].AttributePath)
	}

	t.Run("Failed check", func(t *testing.T) {
		diags := warn(t, list, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationIpAccessCheck(rules).Times(1).Return(nil, errors.New("server is down"))
		})

		assertNotChecked(t, diags, "server is down")
	})

	t.Run("Key without permission", func(t *testing.T) {
		assert.Empty(t, warn(t, list, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationIpAccessCheck(rules).Times(1).Return(nil, http.NewMockFailedResponseError(403))
		}))
	})

	unknown := cty.UnknownVal(cty.String)

	for name, value := range map[string]cty.Value{
		"Unknown list":   cty.UnknownVal(cty.Set(blockType)),
		"Unknown block":  cty.SetVal([]cty.Value{cty.UnknownVal(blockType)}),
		"Unknown entry":  cty.SetVal([]cty.Value{block(unknown, cty.StringVal("deny"))}),
		"Unknown action": cty.SetVal([]cty.Value{block(cty.StringVal("198.51.100.7"), unknown)}),
	} {
		t.Run(name, func(t *testing.T) {
			assertNotChecked(t, warn(t, value, nil), "known only after apply")
		})
	}

	t.Run("Unknown description", func(t *testing.T) {
		value := cty.SetVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
			"entry": cty.StringVal("198.51.100.7"), "action": cty.StringVal("deny"), "description": unknown,
		})})

		diags := warn(t, value, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationIpAccessCheck(rules).Times(1).Return(&client.OrganizationIpAccessCheck{Ip: "203.0.113.7"}, nil)
		})

		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Summary, "203.0.113.7")
	})

	for name, value := range map[string]cty.Value{
		"Null":           cty.NullVal(cty.Set(blockType)),
		"Empty":          cty.SetValEmpty(blockType),
		"Invalid entry":  cty.SetVal([]cty.Value{block(cty.StringVal("nope"), cty.StringVal("deny"))}),
		"Invalid action": cty.SetVal([]cty.Value{block(cty.StringVal("198.51.100.7"), cty.StringVal("block"))}),
	} {
		t.Run(name, func(t *testing.T) {
			assert.Empty(t, warn(t, value, nil))
		})
	}

	t.Run("No client, as in terraform validate", func(t *testing.T) {
		resp := &schema.ValidateResourceConfigFuncResponse{}

		warnIpAllowlistLockout(func() any { return nil })(t.Context(), schema.ValidateResourceConfigFuncRequest{
			RawConfig: cty.ObjectVal(map[string]cty.Value{"ip_allowlist": list}),
		}, resp)

		assert.Empty(t, resp.Diagnostics)
	})
}
