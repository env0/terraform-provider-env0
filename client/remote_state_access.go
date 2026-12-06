package client

import "strings"

type RemoteStateAccessConfiguration struct {
	EnvironmentId                    string   `json:"environmentId"`
	AccessibleFromEntireOrganization bool     `json:"accessibleFromEntireOrganization"`
	AllowedProjectIds                []string `json:"allowedProjectIds"                tfschema:",omitempty"`
}

type RemoteStateAccessConfigurationCreate struct {
	AccessibleFromEntireOrganization bool     `json:"accessibleFromEntireOrganization"`
	AllowedProjectIds                []string `json:"allowedProjectIds"`
}

// RemoteStateAccessConfiguration may return a configuration shared with other reads of the same
// environment in one batch: callers must not modify it.
func (client *ApiClient) RemoteStateAccessConfiguration(environmentId string) (*RemoteStateAccessConfiguration, error) {
	return client.stateAccessLoader.get(environmentId)
}

func (client *ApiClient) remoteStateAccessConfiguration(environmentId string) (*RemoteStateAccessConfiguration, error) {
	var result RemoteStateAccessConfiguration

	if err := client.http.Get("/remote-backend/states/"+environmentId+"/access-control", nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// remoteStateAccessConfigurationsByIds returns the state access configuration of each environment
// among environmentIds that the API key may view, in the shape of the single GET.
func (client *ApiClient) remoteStateAccessConfigurationsByIds(environmentIds []string) (map[string]*RemoteStateAccessConfiguration, error) {
	organizationId, err := client.OrganizationId()
	if err != nil {
		return nil, err
	}

	var result []RemoteStateAccessConfiguration

	err = client.http.Get("/remote-backend/states/access-control", map[string]string{
		"organizationId": organizationId,
		"environmentIds": strings.Join(environmentIds, ","),
	}, &result)
	if err != nil {
		return nil, err
	}

	configurations := make(map[string]*RemoteStateAccessConfiguration, len(result))
	for i := range result {
		configurations[result[i].EnvironmentId] = &result[i]
	}

	return configurations, nil
}

func (client *ApiClient) RemoteStateAccessConfigurationCreate(environmentId string, payload RemoteStateAccessConfigurationCreate) (*RemoteStateAccessConfiguration, error) {
	// The API doesn't accept "null". If the array isn't set, pass "[]" instead.
	if payload.AllowedProjectIds == nil {
		payload.AllowedProjectIds = []string{}
	}

	var result RemoteStateAccessConfiguration
	if err := client.http.Put("/remote-backend/states/"+environmentId+"/access-control", payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (client *ApiClient) RemoteStateAccessConfigurationDelete(environmentId string) error {
	return client.http.Delete("/remote-backend/states/"+environmentId+"/access-control", nil)
}
