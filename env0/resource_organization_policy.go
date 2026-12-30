package env0

import (
	"context"
	"errors"
	"fmt"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/env0/terraform-provider-env0/client/http"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceOrganizationPolicy() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceOrganizationPolicyCreateOrUpdate,
		ReadContext:   resourceOrganizationPolicyRead,
		UpdateContext: resourceOrganizationPolicyCreateOrUpdate,
		DeleteContext: resourceOrganizationPolicyDelete,

		Schema: map[string]*schema.Schema{
			"max_ttl": {
				Type:             schema.TypeString,
				Description:      "the maximum environment time-to-live allowed on deploy time. Format is <number>-<M/w/d/h> (Examples: 12-h, 3-d, 1-w, 1-M). Omit for infinite ttl. must be equal or longer than default_ttl",
				Optional:         true,
				ValidateDiagFunc: ValidateTtl,
			},
			"default_ttl": {
				Type:             schema.TypeString,
				Description:      "the default environment time-to-live allowed on deploy time. Format is <number>-<M/w/d/h> (Examples: 12-h, 3-d, 1-w, 1-M). Omit for infinite ttl. must be equal or shorter than max_ttl",
				Optional:         true,
				ValidateDiagFunc: ValidateTtl,
			},
			"do_not_report_skipped_status_checks": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"do_not_consider_merge_commits_for_pr_plans": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"enable_oidc": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "set to 'true' to enable OIDC token (JWT) availability during env0 deployments (defaults to 'false')",
			},
			"enforce_pr_commenter_permissions": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "set to 'true' to enforce PR commenter permissions during env0 deployments (defaults to 'false'). Destroying the resource leaves this setting unchanged",
			},
			"allow_mergeable_bypass_for_pr_apply": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "set to 'true' to allow bypassing the PR mergeability check for env0/Apply status checks on GitHub (defaults to 'false')",
			},
			"require_destroy_environment_permission": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "set to 'true' to require the 'DESTROY_ENVIRONMENT' permission to destroy an environment, approve a destroy or destroy a workflow sub-environment. The first time it turns on, env0 adds 'DESTROY_ENVIRONMENT' to every custom role with 'RUN_PLAN' or 'RUN_APPLY', so add it to the 'env0_custom_role' resources that keep destroy. Omit it to keep the organization's current setting. Destroying the resource leaves this setting unchanged",
			},
			"ip_allowlist": {
				Type:       schema.TypeSet,
				Optional:   true,
				Computed:   true,
				ConfigMode: schema.SchemaConfigModeAttr,
				MaxItems:   300,
				Description: "the organization's IP allow and deny rules, at most 300. Each rule has an `entry` (required): an address ('198.51.100.7'), a CIDR subnet ('198.51.100.0/28') or a range ('198.51.100.40-198.51.100.60'), IPv4 or IPv6; " +
					"an `action`: 'allow' (default) or 'deny'; and a `description` of at most 255 characters. The `ip_allowlist = [...]` form needs all three in every rule. " +
					"A deny rule always wins. With any allow rule, only allowed IPs get in; with only deny rules, every other IP is allowed. " +
					"Deny rules must be enabled for the organization. Include the IPs Terraform runs from, or env0 refuses the next run; the plan warns when the list refuses the IP it runs from, or when it cannot check it. Reading or changing the list, and the refusal warning, need an API key with the Edit Organization Settings permission. " +
					"Omit it to keep the current list, set it to `[]` to clear it. Destroying the resource leaves it unchanged",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"entry": {
							Type:             schema.TypeString,
							Required:         true,
							Description:      "an IP address (198.51.100.7), a CIDR subnet (198.51.100.0/28) or a range (198.51.100.40-198.51.100.60)",
							ValidateDiagFunc: validateIpAllowlistEntry,
						},
						"action": {
							Type:             schema.TypeString,
							Optional:         true,
							Default:          ipRuleActionAllow,
							Description:      "'allow' or 'deny' (defaults to 'allow')",
							ValidateDiagFunc: NewStringInValidator([]string{ipRuleActionAllow, ipRuleActionDeny}),
						},
						"description": {
							Type:             schema.TypeString,
							Optional:         true,
							Description:      "a note about the rule, at most 255 characters",
							ValidateDiagFunc: validateIpRuleDescription,
						},
					},
				},
			},
		},
	}
}

func resourceOrganizationPolicyRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	organization, err := apiClient.Organization()
	if err != nil {
		return diag.Errorf("could not get organization (for organization policy): %v", err)
	}

	if err := writeResourceData(&organization, d); err != nil {
		return diag.Errorf("schema resource data serialization failed: %v", err)
	}

	return setOrganizationIpAllowlist(d, organization)
}

func setOrganizationIpAllowlist(d *schema.ResourceData, organization client.Organization) diag.Diagnostics {
	if err := d.Set("ip_allowlist", fromOrganizationIpRules(organization.IpAllowlist)); err != nil {
		return diag.Errorf("failed to set ip_allowlist: %v", err)
	}

	return nil
}

// Validate that default ttl is "less than or equal" max ttl.
func validateTtl(defaultTtl *string, maxTtl *string) error {
	defaultDuration, err := ttlToDuration(defaultTtl)
	if err != nil {
		return fmt.Errorf("invalid default ttl: %w", err)
	}

	maxDuration, err := ttlToDuration(maxTtl)
	if err != nil {
		return fmt.Errorf("invalid max ttl: %w", err)
	}

	if maxDuration < defaultDuration {
		// maxTtl is non-nil here; defaultTtl may be nil (infinite).
		return fmt.Errorf("default ttl must not be larger than max ttl (%s)", *maxTtl)
	}

	return nil
}

func resourceOrganizationPolicyCreateOrUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	var payload client.OrganizationPolicyUpdatePayload
	if err := readResourceData(&payload, d); err != nil {
		return diag.Errorf("schema resource data deserialization failed: %v", err)
	}

	if d.GetRawConfig().GetAttr("require_destroy_environment_permission").IsNull() {
		payload.RequireDestroyEnvironmentPermission = nil
	}

	// Sent only when it changes, because every request that carries it writes an audit event.
	configured := !d.GetRawConfig().GetAttr("ip_allowlist").IsNull()
	if configured && (d.IsNewResource() || d.HasChange("ip_allowlist")) {
		payload.IpAllowlist = toOrganizationIpRules(d.Get("ip_allowlist").(*schema.Set).List())
	}

	if err := validateTtl(payload.DefaultTtl, payload.MaxTtl); err != nil {
		return diag.FromErr(err)
	}

	organization, err := apiClient.OrganizationPolicyUpdate((payload))
	if err != nil {
		return diag.Errorf("could not update organization policy: %v", err)
	}

	d.SetId(organization.Id)

	return setOrganizationIpAllowlist(d, *organization)
}

// Resource validation is the only plan-time hook that can warn without blocking the plan.
// Terraform also runs it with no configured client (terraform validate), which skips the check.
func warnIpAllowlistLockout(meta func() any) schema.ValidateRawResourceConfigFunc {
	return func(ctx context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
		apiClient, ok := meta().(client.ApiClientInterface)
		if !ok {
			return
		}

		resp.Diagnostics = ipAllowlistLockoutWarning(ctx, apiClient, req.RawConfig.GetAttr("ip_allowlist"))
	}
}

func ipAllowlistLockoutWarning(ctx context.Context, apiClient client.ApiClientInterface, list cty.Value) diag.Diagnostics {
	rules, known := configuredIpRules(list)
	if !known {
		return ipAllowlistNotCheckedWarning("An entry or action is known only after apply.")
	}

	if len(rules) == 0 {
		return nil
	}

	check, err := apiClient.OrganizationIpAccessCheck(rules)
	if err != nil {
		tflog.Warn(ctx, "Could not check whether ip_allowlist refuses the caller's IP", map[string]any{"error": err.Error()})

		// A key that cannot edit organization settings cannot run the check.
		var failedResponse *http.FailedResponseError
		if errors.As(err, &failedResponse) && failedResponse.Forbidden() {
			return nil
		}

		return ipAllowlistNotCheckedWarning(fmt.Sprintf("The check failed: %v.", err))
	}

	if check.Allowed {
		return nil
	}

	return diag.Diagnostics{{
		Severity:      diag.Warning,
		Summary:       fmt.Sprintf("This ip_allowlist refuses %s, the IP this run calls env0 from", check.Ip),
		Detail:        "After it is applied, env0 refuses calls from this IP, including the rest of this run. Add an allow rule for it or remove the deny rule that matches it. Ignore this if Terraform applies from another IP.",
		AttributePath: cty.GetAttrPath("ip_allowlist"),
	}}
}

func ipAllowlistNotCheckedWarning(reason string) diag.Diagnostics {
	return diag.Diagnostics{{
		Severity:      diag.Warning,
		Summary:       "Could not check whether ip_allowlist refuses the IP this run calls env0 from",
		Detail:        reason + " Make sure the list allows that IP, or env0 refuses it once the list is applied.",
		AttributePath: cty.GetAttrPath("ip_allowlist"),
	}}
}

// configuredIpRules returns no rules when there is nothing to check: no list, or a rule that schema
// validation rejects. known is false when the check needs a value that is known only after apply.
func configuredIpRules(list cty.Value) (rules []client.IpAllowlistRule, known bool) {
	if list.IsNull() {
		return nil, true
	}

	if !list.IsKnown() {
		return nil, false
	}

	stringOr := func(value cty.Value, fallback string) string {
		if value.IsNull() || !value.IsKnown() {
			return fallback
		}

		return value.AsString()
	}

	blocks := make([]any, 0, list.LengthInt())

	for _, block := range list.AsValueSlice() {
		if block.IsNull() {
			return nil, true
		}

		if !block.IsKnown() || !block.GetAttr("entry").IsKnown() || !block.GetAttr("action").IsKnown() {
			return nil, false
		}

		entry := stringOr(block.GetAttr("entry"), "")
		action := stringOr(block.GetAttr("action"), ipRuleActionAllow)

		if checkIpAllowlistEntry(entry) != nil || (action != ipRuleActionAllow && action != ipRuleActionDeny) {
			return nil, true
		}

		blocks = append(blocks, map[string]any{
			"entry":       entry,
			"action":      action,
			"description": stringOr(block.GetAttr("description"), ""),
		})
	}

	return toOrganizationIpRules(blocks), true
}

func resourceOrganizationPolicyDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	// In cases of a "DELETE", update the organization policy to default values.
	// The API patches policies, so an omitted boolean keeps its current value. EnforcePrCommenterPermissions is
	// omitted on purpose: turning it off loosens security, and the API rejects that while requireVerifiedVcsUserIds is on.
	payload := client.OrganizationPolicyUpdatePayload{
		DoNotReportSkippedStatusChecks:      new(false),
		DoNotConsiderMergeCommitsForPrPlans: new(false),
		EnableOidc:                          new(false),
		AllowMergeableBypassForPrApply:      new(false),
	}
	if _, err := apiClient.OrganizationPolicyUpdate(payload); err != nil {
		return diag.Errorf("could not update organization policy to default values: %v", err)
	}

	return nil
}
