package client

import "strings"

func (client *ApiClient) EnvironmentDriftDetection(environmentId string) (EnvironmentSchedulingExpression, error) {
	return client.driftDetectionLoader.get(environmentId)
}

func (client *ApiClient) environmentDriftDetection(environmentId string) (EnvironmentSchedulingExpression, error) {
	var result EnvironmentSchedulingExpression

	err := client.http.Get("/scheduling/drift-detection/environments/"+environmentId, nil, &result)
	if err != nil {
		return result, err
	}

	return result, nil
}

// environmentDriftDetectionsByIds returns the drift detection of each environment among
// environmentIds that the API key may view, in the shape of the single GET. An environment without
// drift detection is left out, so its single GET reports the error.
func (client *ApiClient) environmentDriftDetectionsByIds(environmentIds []string) (map[string]EnvironmentSchedulingExpression, error) {
	organizationId, err := client.OrganizationId()
	if err != nil {
		return nil, err
	}

	var result []struct {
		EnvironmentId string `json:"environmentId"`
		EnvironmentSchedulingExpression
	}

	err = client.http.Get("/scheduling/drift-detection/environments", map[string]string{
		"organizationId": organizationId,
		"environmentIds": strings.Join(environmentIds, ","),
	}, &result)
	if err != nil {
		return nil, err
	}

	driftDetections := make(map[string]EnvironmentSchedulingExpression, len(result))
	for _, driftDetection := range result {
		driftDetections[driftDetection.EnvironmentId] = driftDetection.EnvironmentSchedulingExpression
	}

	return driftDetections, nil
}

func (client *ApiClient) EnvironmentUpdateDriftDetection(environmentId string, payload EnvironmentSchedulingExpression) (EnvironmentSchedulingExpression, error) {
	var result EnvironmentSchedulingExpression

	err := client.http.Patch("/scheduling/drift-detection/environments/"+environmentId, payload, &result)
	if err != nil {
		return EnvironmentSchedulingExpression{}, err
	}

	return result, nil
}

func (client *ApiClient) EnvironmentStopDriftDetection(environmentId string) error {
	err := client.http.Patch("/scheduling/drift-detection/environments/"+environmentId, EnvironmentSchedulingExpression{Enabled: false}, &EnvironmentScheduling{})
	if err != nil {
		return err
	}

	return nil
}
