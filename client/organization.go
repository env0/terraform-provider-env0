package client

import (
	"errors"
	"fmt"
)

type Organization struct {
	Id                                  string  `json:"id"`
	Name                                string  `json:"name"`
	MaxTtl                              *string `json:"maxTtl"`
	DefaultTtl                          *string `json:"defaultTtl"`
	DoNotReportSkippedStatusChecks      bool    `json:"doNotReportSkippedStatusChecks"`
	DoNotConsiderMergeCommitsForPrPlans bool    `json:"doNotConsiderMergeCommitsForPrPlans"`
	EnableOidc                          bool    `json:"enableOidc"`
	EnforcePrCommenterPermissions       bool    `json:"enforcePrCommenterPermissions"`
	AllowMergeableBypassForPrApply      bool    `json:"allowMergeableBypassForPrApply"`
	RequireDestroyEnvironmentPermission bool    `json:"requireDestroyEnvironmentPermission"`
	Description                         string  `json:"description"`
	PhotoUrl                            string  `json:"photoUrl"`
	CreatedBy                           string  `json:"createdBy"`
	CreatedAt                           string  `json:"createdAt"`
	UpdatedAt                           string  `json:"updatedAt"`
	Role                                string  `json:"role"`
	IsSelfHostedK8s                     bool    `json:"isSelfHostedK8s"                     tfschema:"is_self_hosted"`

	IpAllowlist []IpAllowlistRule `json:"ipAllowlist" tfschema:"-"`
	// A refused organization comes back with only its id, name and one of these flags, not its settings.
	IpBlocked   bool `json:"ipBlocked"   tfschema:"-"`
	SsoRequired bool `json:"ssoRequired" tfschema:"-"`
}

type OrganizationPolicyUpdatePayload struct {
	MaxTtl                              *string `json:"maxTtl"`
	DefaultTtl                          *string `json:"defaultTtl"`
	DoNotReportSkippedStatusChecks      *bool   `json:"doNotReportSkippedStatusChecks,omitempty"`
	DoNotConsiderMergeCommitsForPrPlans *bool   `json:"doNotConsiderMergeCommitsForPrPlans,omitempty"`
	EnableOidc                          *bool   `json:"enableOidc,omitempty"`
	EnforcePrCommenterPermissions       *bool   `json:"enforcePrCommenterPermissions,omitempty"`
	AllowMergeableBypassForPrApply      *bool   `json:"allowMergeableBypassForPrApply,omitempty"`
	RequireDestroyEnvironmentPermission *bool   `json:"requireDestroyEnvironmentPermission,omitempty"`

	// omitzero: a nil list keeps the organization's rules, an empty one clears them.
	IpAllowlist []IpAllowlistRule `json:"ipAllowlist,omitzero" tfschema:"-"`
}

type OrganizationIpAccessCheckPayload struct {
	Rules []IpAllowlistRule `json:"rules"`
}

type OrganizationIpAccessCheck struct {
	Ip      string `json:"ip"`
	Allowed bool   `json:"allowed"`
}

func (client *ApiClient) Organization() (Organization, error) {
	organization, err := client.assignedOrganization()
	if err != nil {
		return Organization{}, err
	}

	if organization.IpBlocked {
		return Organization{}, fmt.Errorf("env0 refuses calls from this IP: it is not in the IP allowlist of organization %s", organization.Id)
	}

	if organization.SsoRequired {
		return Organization{}, fmt.Errorf("env0 refuses this personal API key: organization %s requires SSO, and the key's owner does not sign in through it", organization.Id)
	}

	return organization, nil
}

func (client *ApiClient) assignedOrganization() (Organization, error) {
	var result []Organization

	err := client.http.Get("/organizations", nil, &result)
	if err != nil {
		return Organization{}, err
	}

	if len(result) != 1 {
		if client.defaultOrganizationId != "" {
			for _, organization := range result {
				if organization.Id == client.defaultOrganizationId {
					return organization, nil
				}
			}

			return Organization{}, fmt.Errorf("the api key is not assigned to organization id: %s", client.defaultOrganizationId)
		}

		return Organization{}, errors.New("server responded with too many organizations (set a default organization id in the provider settings)")
	}

	return result[0], nil
}

// OrganizationId is called from parallel resource reads and the batch loaders, so the cache is
// locked. Holding the lock through the lookup also makes concurrent first calls share one GET.
func (client *ApiClient) OrganizationId() (string, error) {
	client.organizationIdMu.Lock()
	defer client.organizationIdMu.Unlock()

	if client.cachedOrganizationId != "" {
		return client.cachedOrganizationId, nil
	}

	organization, err := client.Organization()
	if err != nil {
		return "", err
	}

	client.cachedOrganizationId = organization.Id

	return client.cachedOrganizationId, nil
}

func (client *ApiClient) OrganizationPolicyUpdate(payload OrganizationPolicyUpdatePayload) (*Organization, error) {
	id, err := client.OrganizationId()
	if err != nil {
		return nil, err
	}

	if payload.DefaultTtl != nil && *payload.DefaultTtl == "" {
		payload.DefaultTtl = nil
	}

	if payload.MaxTtl != nil && *payload.MaxTtl == "" {
		payload.MaxTtl = nil
	}

	var result Organization
	if err := client.http.Post("/organizations/"+id+"/policies", payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// OrganizationIpAccessCheck asks whether draft rules allow the IP this client calls from.
func (client *ApiClient) OrganizationIpAccessCheck(rules []IpAllowlistRule) (*OrganizationIpAccessCheck, error) {
	id, err := client.OrganizationId()
	if err != nil {
		return nil, err
	}

	var result OrganizationIpAccessCheck
	if err := client.http.Post("/organizations/"+id+"/ip-access/check", OrganizationIpAccessCheckPayload{Rules: rules}, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (client *ApiClient) OrganizationUserUpdateRole(userId string, roleId string) error {
	id, err := client.OrganizationId()
	if err != nil {
		return err
	}

	return client.http.Put("/organizations/"+id+"/users/"+userId+"/role", roleId, nil)
}
