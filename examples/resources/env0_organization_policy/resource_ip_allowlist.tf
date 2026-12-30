resource "env0_organization_policy" "ip_list" {
  # Include the IPs Terraform runs from, or env0 refuses the next run.
  ip_allowlist {
    entry       = "198.51.100.0/24"
    description = "Office network"
  }

  ip_allowlist {
    entry  = "198.51.100.40-198.51.100.60"
    action = "deny"
  }
}

# The same list kept in a CSV file with the columns entry, action and description, as downloaded from the env0 console.
# Use one of the two forms: an organization has a single policy.
resource "env0_organization_policy" "ip_list_from_csv" {
  # Assigned with "=", so an emptied file clears the list. A dynamic block over an emptied file would keep it.
  # The console's file starts with a byte order mark, and an empty list's file holds example rows that start with "#".
  # It also puts an apostrophe before a description that starts with =, +, - or @. Remove it from the file.
  ip_allowlist = [
    for rule in csvdecode(trimprefix(file("${path.module}/ip-list.csv"), "\ufeff")) : {
      entry       = rule.entry
      action      = rule.action
      description = rule.description
    } if !startswith(rule.entry, "#")
  ]
}
