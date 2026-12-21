package client

type GitToken struct {
	Id                         string                      `json:"id"`
	Name                       string                      `json:"name"`
	Value                      string                      `json:"value"                                tfschema:"-"`
	OrganizationId             string                      `json:"organizationId"`
	AzureDevOpsManagedIdentity *AzureDevOpsManagedIdentity `json:"azureDevOpsManagedIdentity,omitempty" tfschema:"-"`
}

type AzureDevOpsManagedIdentity struct {
	TenantId         string `json:"tenantId"`
	ClientId         string `json:"clientId"`
	OrganizationName string `json:"organizationName"`
}

type AzureDevOpsManagedIdentityTokenCreatePayload struct {
	GitProvider     string                     `json:"gitProvider"`
	OrganizationId  string                     `json:"organizationId"`
	ManagedIdentity AzureDevOpsManagedIdentity `json:"managedIdentity"`
}

type GitTokenCreatePayload struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type GitTokenCreatePayloadWith struct {
	GitTokenCreatePayload
	OrganizationId string `json:"organizationId"`
	Type           string `json:"type"`
}

type GitTokenUpdatePayload struct {
	Value string `json:"value"`
}

type GitTokenUpdatePayloadWith struct {
	GitTokenUpdatePayload
	OrganizationId string `json:"organizationId"`
}

func (client *ApiClient) GitTokenCreate(payload GitTokenCreatePayload) (*GitToken, error) {
	organizationId, err := client.OrganizationId()
	if err != nil {
		return nil, err
	}

	payloadWith := GitTokenCreatePayloadWith{
		GitTokenCreatePayload: payload,
		OrganizationId:        organizationId,
		Type:                  "GIT",
	}

	var result GitToken
	if err := client.http.Post("/tokens", payloadWith, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// POST /tokens rejects a managed identity. POST /tokens/git returns the organization's token for the same identity
// when one exists.
func (client *ApiClient) AzureDevOpsManagedIdentityTokenCreate(identity AzureDevOpsManagedIdentity) (*GitToken, error) {
	organizationId, err := client.OrganizationId()
	if err != nil {
		return nil, err
	}

	payload := AzureDevOpsManagedIdentityTokenCreatePayload{
		GitProvider:     "AzureDevOps",
		OrganizationId:  organizationId,
		ManagedIdentity: identity,
	}

	var result GitToken
	if err := client.http.Post("/tokens/git", payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (client *ApiClient) GitTokenUpdate(id string, payload GitTokenUpdatePayload) (*GitToken, error) {
	organizationId, err := client.OrganizationId()
	if err != nil {
		return nil, err
	}

	payloadWith := GitTokenUpdatePayloadWith{
		GitTokenUpdatePayload: payload,
		OrganizationId:        organizationId,
	}

	var result GitToken
	if err := client.http.Put("/tokens/"+id, payloadWith, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (client *ApiClient) GitToken(id string) (*GitToken, error) {
	var result GitToken
	if err := client.http.Get("/tokens/"+id, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (client *ApiClient) GitTokenDelete(id string) error {
	return client.http.Delete("/tokens/"+id, nil)
}

func (client *ApiClient) GitTokens() ([]GitToken, error) {
	organizationId, err := client.OrganizationId()
	if err != nil {
		return nil, err
	}

	var result []GitToken
	if err := client.http.Get("/tokens", map[string]string{"organizationId": organizationId, "type": "GIT"}, &result); err != nil {
		return nil, err
	}

	return result, err
}
