data "env0_organization" "my_organization" {}

output "organization_name" {
  value = data.env0_organization.my_organization.name
}

resource "env0_organization_policy" "my_organization_policy" {
  max_ttl                                    = "2-M"
  default_ttl                                = var.second_run ? "7-h" : "13-h"
  do_not_consider_merge_commits_for_pr_plans = var.second_run ? false : true
  enable_oidc                                = var.second_run ? false : true
  enforce_pr_commenter_permissions           = var.second_run ? false : true

  # The allow rules cover every address, so the suite's shared organization cannot be locked out.
  # The second run clears the list, because destroy keeps it.
  ip_allowlist = [for rule in [
    { entry = "0.0.0.0/0", action = "allow", description = "Any IPv4" },
    { entry = "::/0", action = "allow", description = "Any IPv6" },
    { entry = "198.51.100.0/24", action = "deny", description = "Documentation range" },
  ] : rule if !var.second_run]
}

output "ip_allowlist_rules_count" {
  value = tostring(length(env0_organization_policy.my_organization_policy.ip_allowlist))
}
