package env0

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
)

const (
	ipRuleActionAllow       = "allow"
	ipRuleActionDeny        = "deny"
	maxIpRuleDescriptionLen = 255
)

func validateIpRuleDescription(i any, p cty.Path) diag.Diagnostics {
	if utf8.RuneCountInString(i.(string)) > maxIpRuleDescriptionLen {
		return fieldError(p, fmt.Sprintf("must be at most %d characters", maxIpRuleDescriptionLen))
	}

	return nil
}

func validateIpAllowlistEntry(i any, p cty.Path) diag.Diagnostics {
	entry := i.(string)
	if err := checkIpAllowlistEntry(entry); err != nil {
		return diag.Errorf("invalid ip_allowlist entry '%s': %v. Use an address (198.51.100.7), a CIDR subnet (198.51.100.0/28) or a range (198.51.100.40-198.51.100.60)", entry, err)
	}

	return nil
}

// netip matches the server's checks: it rejects IPv4 octets with leading zeros and any whitespace,
// so an entry that passes is stored and read back unchanged.
func checkIpAllowlistEntry(entry string) error {
	if strings.Contains(entry, "/") {
		_, err := netip.ParsePrefix(entry)

		return err
	}

	if startText, endText, isRange := strings.Cut(entry, "-"); isRange {
		start, err := parseIpAllowlistAddr(startText)
		if err != nil {
			return err
		}

		end, err := parseIpAllowlistAddr(endText)
		if err != nil {
			return err
		}

		if start.BitLen() != end.BitLen() {
			return errors.New("both ends of a range must be in the same IP family")
		}

		if start.Compare(end) > 0 {
			return errors.New("the range start is after its end")
		}

		return nil
	}

	_, err := parseIpAllowlistAddr(entry)

	return err
}

func parseIpAllowlistAddr(text string) (netip.Addr, error) {
	addr, err := netip.ParseAddr(text)
	if err == nil && addr.Zone() != "" {
		return addr, errors.New("IPv6 zones are not supported")
	}

	return addr, err
}

// Same conversion as the env0 UI. Entries are validated already.
func toIpAllowlistRules(entries []any) []client.IpAllowlistRule {
	rules := make([]client.IpAllowlistRule, 0, len(entries))

	for _, e := range entries {
		rules = append(rules, toIpAllowlistRule(e.(string)))
	}

	return rules
}

func toIpAllowlistRule(entry string) client.IpAllowlistRule {
	family := "ipv4"
	if strings.Contains(entry, ":") {
		family = "ipv6"
	}

	if network, prefixText, isSubnet := strings.Cut(entry, "/"); isSubnet {
		prefix, _ := strconv.Atoi(prefixText)

		return client.IpAllowlistRule{Type: "subnet", Network: network, Prefix: &prefix, Family: family}
	}

	if start, end, isRange := strings.Cut(entry, "-"); isRange {
		return client.IpAllowlistRule{Type: "range", Start: start, End: end, Family: family}
	}

	return client.IpAllowlistRule{Type: "address", Address: entry, Family: family}
}

func fromIpAllowlistRules(rules []client.IpAllowlistRule) []string {
	entries := make([]string, 0, len(rules))

	for _, rule := range rules {
		entries = append(entries, ipAllowlistRuleEntry(rule))
	}

	return entries
}

func ipAllowlistRuleEntry(rule client.IpAllowlistRule) string {
	switch rule.Type {
	case "subnet":
		prefix := 0
		if rule.Prefix != nil {
			prefix = *rule.Prefix
		}

		return fmt.Sprintf("%s/%d", rule.Network, prefix)
	case "range":
		return rule.Start + "-" + rule.End
	default:
		return rule.Address
	}
}

// The API drops the "allow" action and rejects any action while deny rules are off, so only deny is sent.
func toOrganizationIpRules(blocks []any) []client.IpAllowlistRule {
	rules := make([]client.IpAllowlistRule, 0, len(blocks))

	for _, b := range blocks {
		block := b.(map[string]any)
		rule := toIpAllowlistRule(block["entry"].(string))
		rule.Description = block["description"].(string)

		if block["action"].(string) == ipRuleActionDeny {
			rule.Action = ipRuleActionDeny
		}

		rules = append(rules, rule)
	}

	return rules
}

func fromOrganizationIpRules(rules []client.IpAllowlistRule) []any {
	blocks := make([]any, 0, len(rules))

	for _, rule := range rules {
		action := rule.Action
		if action == "" {
			action = ipRuleActionAllow
		}

		blocks = append(blocks, map[string]any{
			"entry":       ipAllowlistRuleEntry(rule),
			"action":      action,
			"description": rule.Description,
		})
	}

	return blocks
}
