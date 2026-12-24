package env0

import (
	"context"
	"fmt"
	"math/rand/v2"
	nethttp "net/http"
	"os"
	"strings"
	"time"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/env0/terraform-provider-env0/client/http"
	"github.com/env0/terraform-provider-env0/client/http/ratelimiter"
	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
)

func Provider(version string) plugin.ProviderFunc {
	return func() *schema.Provider {
		apiKeyEnv := "ENV0_API_KEY"
		apiSecretEnv := "ENV0_API_SECRET"
		apiOrganizationIdEnv := "ENV0_ORGANIZATION_ID"

		// version "TEST" is used for acceptance testing the provider with env variables.
		// must use different env variables to prevent race conditions with other acceptance tests that run in parallel.
		if version == "TEST" {
			version = ""
			apiKeyEnv = "ENV0_API_KEY_TEST"
			apiSecretEnv = "ENV0_API_SECRET_TEST"
		}

		provider := &schema.Provider{
			Schema: map[string]*schema.Schema{
				"api_endpoint": {
					Type:        schema.TypeString,
					Description: "env0 API endpoint. This can also be set via the ENV0_API_ENDPOINT environment variable, and is usually used for testing purposes.",
					DefaultFunc: schema.EnvDefaultFunc("ENV0_API_ENDPOINT", "https://api.env0.com/"),
					Optional:    true,
				},
				"api_key": {
					Type:        schema.TypeString,
					Description: "env0 API key. This field can be removed from the provider block; instead of the field, you can set the value via the ENV0_API_KEY environment variable.",
					DefaultFunc: schema.EnvDefaultFunc(apiKeyEnv, nil),
					Optional:    true,
					Sensitive:   true,
				},
				"api_secret": {
					Type:        schema.TypeString,
					Description: "env0 API secret. This field can be removed from the provider block; instead of the field, you can set the value via the ENV0_API_SECRET environment variable.",
					DefaultFunc: schema.EnvDefaultFunc(apiSecretEnv, nil),
					Optional:    true,
					Sensitive:   true,
				},
				"organization_id": {
					Type:        schema.TypeString,
					Description: "when the API key is associated with multiple organizations, this field is required. If an API key has one organization, this field is ignored. This can also be set via the ENV0_ORGANIZATION_ID environment variable.",
					DefaultFunc: schema.EnvDefaultFunc(apiOrganizationIdEnv, nil),
					Optional:    true,
				},
				"max_requests_per_minute": {
					Type:             schema.TypeInt,
					Description:      fmt.Sprintf("the maximum number of requests per minute that the provider sends to the env0 API, across all endpoints, from 1 to %d. Defaults to %d. Increase it to refresh large states faster. The per-endpoint limits of the env0 API still apply. This can also be set via the ENV0_MAX_REQUESTS_PER_MINUTE environment variable.", maxAllowedRequestsPerMinute, defaultMaxRequestsPerMinute),
					DefaultFunc:      schema.EnvDefaultFunc("ENV0_MAX_REQUESTS_PER_MINUTE", defaultMaxRequestsPerMinute),
					Optional:         true,
					ValidateDiagFunc: validation.ToDiagFunc(validation.IntBetween(1, maxAllowedRequestsPerMinute)),
				},
			},
			DataSourcesMap: map[string]*schema.Resource{
				"env0_organization":              dataOrganization(),
				"env0_project":                   dataProject(),
				"env0_project_policy":            dataPolicy(),
				"env0_configuration_variable":    dataConfigurationVariable(),
				"env0_template":                  dataTemplate(),
				"env0_templates":                 dataTemplates(),
				"env0_ssh_key":                   dataSshKey(),
				"env0_aws_cost_credentials":      dataCredentials(AWS_COST_TYPE),
				"env0_azure_cost_credentials":    dataCredentials(AZURE_COST_TYPE),
				"env0_google_cost_credentials":   dataCredentials(GCP_COST_TYPE),
				"env0_aws_credentials":           dataCredentials(AWS_TYPE),
				"env0_aws_oidc_credentials":      dataOidcCredentials(AWS_OIDC_TYPE),
				"env0_gcp_credentials":           dataCredentials(GCP_TYPE),
				"env0_gcp_oidc_credentials":      dataOidcCredentials(GCP_OIDC_TYPE),
				"env0_azure_credentials":         dataCredentials(AZURE_TYPE),
				"env0_azure_oidc_credentials":    dataOidcCredentials(AZURE_OIDC_TYPE),
				"env0_vault_oidc_credentials":    dataOidcCredentials(VAULT_OIDC_TYPE),
				"env0_aws_eks_credentials":       dataKubernetesCredentials(AWS_EKS_TYPE),
				"env0_azure_aks_credentials":     dataKubernetesCredentials(AZURE_AKS_TYPE),
				"env0_gcp_gke_credentials":       dataKubernetesCredentials(GCP_GKE_TYPE),
				"env0_kubeconfig_credentials":    dataKubernetesCredentials(KUBECONFIG_TYPE),
				"env0_oci_credentials":           dataCredentials(OCI_TYPE),
				"env0_team":                      dataTeam(),
				"env0_teams":                     dataTeams(),
				"env0_environment":               dataEnvironment(),
				"env0_environments":              dataEnvironments(),
				"env0_workflow_triggers":         dataWorkflowTriggers(),
				"env0_notification":              dataNotification(),
				"env0_notifications":             dataNotifications(),
				"env0_module":                    dataModule(),
				"env0_git_token":                 dataGitToken(),
				"env0_api_key":                   dataApiKey(),
				"env0_agents":                    dataAgents(),
				"env0_agent_pool":                dataAgentPool(),
				"env0_user":                      dataUser(),
				"env0_cloud_credentials":         dataCloudCredentials(),
				"env0_project_cloud_credentials": dataProjectCloudCredentials(),
				"env0_source_code_variables":     dataSourceCodeVariables(),
				"env0_ip_ranges":                 dataIpRanges(),
				"env0_agent_values":              dataAgentValues(),
				"env0_custom_role":               dataCustomRole(),
				"env0_custom_roles":              dataCustomRoles(),
				"env0_gpg_key":                   dataGpgKey(),
				"env0_provider":                  dataProvider(),
				"env0_custom_flow":               dataCustomFlow(),
				"env0_approval_policy":           dataApprovalPolicy(),
				"env0_projects":                  dataProjects(),
				"env0_module_testing_project":    dataModuleTestingProject(),
				"env0_variable_set":              dataVariableSet(),
				"env0_github_installation_id":    dataGithubInstallationId(),
				"env0_vcs_connection":            dataVcsConnection(),
			},
			ResourcesMap: map[string]*schema.Resource{
				"env0_project":                                   resourceProject(),
				"env0_project_policy":                            resourceProjectPolicy(),
				"env0_configuration_variable":                    resourceConfigurationVariable(),
				"env0_template":                                  resourceTemplate(),
				"env0_ssh_key":                                   resourceSshKey(),
				"env0_aws_credentials":                           resourceAwsCredentials(),
				"env0_aws_oidc_credentials":                      resourceAwsOidcCredentials(),
				"env0_aws_cost_credentials":                      resourceCostCredentials("aws"),
				"env0_azure_credentials":                         resourceAzureCredentials(),
				"env0_azure_cost_credentials":                    resourceCostCredentials("azure"),
				"env0_azure_oidc_credentials":                    resourceAzureOidcCredentials(),
				"env0_gcp_cost_credentials":                      resourceCostCredentials("google"),
				"env0_gcp_credentials":                           resourceGcpCredentials(),
				"env0_gcp_oidc_credentials":                      resourceGcpOidcCredentials(),
				"env0_vault_oidc_credentials":                    resourceVaultOidcCredentials(),
				"env0_oci_credentials":                           resourceOciCredentials(),
				"env0_template_project_assignment":               resourceTemplateProjectAssignment(),
				"env0_cloud_credentials_project_assignment":      resourceCloudCredentialsProjectAssignment(),
				"env0_cost_credentials_project_assignment":       resourceCostCredentialsProjectAssignment(),
				"env0_team_project_assignment":                   resourceTeamProjectAssignment(),
				"env0_team":                                      resourceTeam(),
				"env0_environment":                               resourceEnvironment(),
				"env0_workflow_triggers":                         resourceWorkflowTriggers(),
				"env0_workflow_trigger":                          resourceWorkflowTrigger(),
				"env0_environment_scheduling":                    resourceEnvironmentScheduling(),
				"env0_environment_drift_detection":               resourceDriftDetection(),
				"env0_notification":                              resourceNotification(),
				"env0_notification_project_assignment":           resourceNotificationProjectAssignment(),
				"env0_log_forwarding":                            resourceLogForwarding(),
				"env0_module":                                    resourceModule(),
				"env0_git_token":                                 resourceGitToken(),
				"env0_api_key":                                   resourceApiKey(),
				"env0_organization_policy":                       resourceOrganizationPolicy(),
				"env0_agent_pool":                                resourceAgentPool(),
				"env0_agent_secret":                              resourceAgentSecret(),
				"env0_agent_project_assignment":                  resourceAgentProjectAssignment(),
				"env0_user_team_assignment":                      resourceUserTeamAssignment(),
				"env0_user_project_assignment":                   resourceUserProjectAssignment(),
				"env0_custom_role":                               resourceCustomRole(),
				"env0_user_organization_assignment":              resourceUserOrganizationAssignment(),
				"env0_custom_flow":                               resourceCustomFlow(),
				"env0_custom_flow_assignment":                    resourceCustomFlowAssignment(),
				"env0_environment_state_access":                  resourceEnvironmentStateAccess(),
				"env0_gpg_key":                                   resourceGpgKey(),
				"env0_provider":                                  resourceProvider(),
				"env0_user_environment_assignment":               resourceUserEnvironmentAssignment(),
				"env0_team_environment_assignment":               resourceTeamEnvironmentAssignment(),
				"env0_team_organization_assignment":              resourceTeamOrganizationAssignment(),
				"env0_approval_policy":                           resourceApprovalPolicy(),
				"env0_approval_policy_assignment":                resourceApprovalPolicyAssignment(),
				"env0_project_budget":                            resourceProjectBudget(),
				"env0_environment_discovery_configuration":       resourceEnvironmentDiscoveryConfiguration(),
				"env0_kubeconfig_credentials":                    resourceKubeconfigCredentials(),
				"env0_aws_eks_credentials":                       resourceAwsEksCredentials(),
				"env0_azure_aks_credentials":                     resourceAzureAksCredentials(),
				"env0_gcp_gke_credentials":                       resourceGcpGkeCredentials(),
				"env0_variable_set":                              resourceVariableSet(),
				"env0_variable_set_assignment":                   resourceVariableSetAssignment(),
				"env0_environment_output_configuration_variable": resourceEnvironmentOutputConfigurationVariable(),
				"env0_aws_cloud_configuration":                   resourceAwsCloudConfiguration(),
				"env0_azure_cloud_configuration":                 resourceAzureCloudConfiguration(),
				"env0_gcp_cloud_configuration":                   resourceGcpCloudConfiguration(),
				"env0_vcs_connection":                            resourceVcsConnection(),
			},
		}

		provider.ConfigureContextFunc = configureProvider(version, provider)
		// Set here because the check needs the configured client, which only the provider holds.
		provider.ResourcesMap["env0_organization_policy"].ValidateRawResourceConfigFuncs = []schema.ValidateRawResourceConfigFunc{warnIpAllowlistLockout(provider.Meta)}

		return provider
	}
}

const (
	retryCount = 10
	// Backoff bounds for every retry. Resty applies them to the no-response case (networking
	// failures) itself, before retryWaitTimeFor gets a say, so both ladders share the cap.
	retryWaitTime    = time.Second
	retryMaxWaitTime = time.Second * 30
	// A 429 is produced by a limit measured over a minute-sized window (API gateway and WAF),
	// so waiting a second or two only burns another attempt on a request that is still blocked.
	// Start much higher than a 5xx does. A Retry-After longer than retryMaxWaitTime is still
	// honored in full: the rate limiter pauses that path for its whole duration (see
	// http.NewHttpClient).
	rateLimitWaitTime = http.DefaultRateLimitPause
	// Attempts allowed for the integration-test-only empty-list retry, counting the first request.
	emptyListMaxAttempts = 3
	// Attempts allowed for the integration-test-only 404 retry, counting the first request.
	notFoundMaxAttempts = 5
	// Attempts allowed for the lockout check, counting the first request. The plan waits for it.
	ipAccessCheckMaxAttempts = 3
	// Requests per minute to a single method + path, which is how the WAF counts (1000/60s).
	// Shared by all of Terraform's parallel operations, and retried attempts count against it too.
	maxRequestsPerMinutePerPath = 950
	// The WAF's critical-path rule allows 200/60s per method + path.
	maxCriticalPathRequestsPerMinute = 190
	// Every request the provider sends per minute, across all paths. A safety net for the backend,
	// not a WAF limit: requests from env0's own agents are exempt from the WAF, so this is the only
	// limit they get. max_requests_per_minute can raise it, up to maxAllowedRequestsPerMinute, so a
	// large state refreshes faster.
	defaultMaxRequestsPerMinute = 2000
	maxAllowedRequestsPerMinute = 4000
)

// retryWaitTimeFor returns how long to wait before the next attempt of a failed request.
// Resty clamps the result to the client's [retry wait time, retry max wait time] range, which is
// what lets the tests shrink the ladder to something that doesn't cost wall time. The clamp also
// means the first non-429 wait is exactly retryWaitTime rather than a jittered value below it,
// which is what resty's own default backoff did before this function existed.
func retryWaitTimeFor(r *resty.Response) time.Duration {
	// Attempt counts the request that just failed, so the first backoff uses exponent 0.
	exponent := max(r.Request.Attempt-1, 0)

	if r.StatusCode() != nethttp.StatusTooManyRequests {
		return jitterBackoff(retryWaitTime, retryMaxWaitTime, exponent)
	}

	if retryAfter, ok := http.ParseRetryAfter(r.Header().Get("Retry-After")); ok {
		// Every request blocked in the same window gets the same Retry-After, so add jitter to
		// keep them from coming back as a single burst the moment it expires.
		return retryAfter + jitter(retryAfter/4)
	}

	return jitterBackoff(rateLimitWaitTime, retryMaxWaitTime, exponent)
}

// jitterBackoff doubles base once per previous attempt, up to maxWait, and randomizes the result
// over [wait/2, wait) so requests that failed together don't retry in lockstep.
func jitterBackoff(base, maxWait time.Duration, exponent int) time.Duration {
	wait := base

	for range exponent {
		if wait >= maxWait {
			break
		}

		wait *= 2
	}

	wait = min(wait, maxWait)

	return wait/2 + jitter(wait/2)
}

// jitter returns a random duration in [0, d).
func jitter(d time.Duration) time.Duration {
	if d <= 0 {
		return 0
	}

	return rand.N(d)
}

func createRestyClient(ctx context.Context) *resty.Client {
	var isIntegrationTest bool

	if os.Getenv("INTEGRATION_TESTS") == "1" {
		isIntegrationTest = true
	}

	subCtx := tflog.NewSubsystem(ctx, "env0_api_client")

	return resty.New().SetRetryCount(retryCount).
		SetRetryWaitTime(retryWaitTime).
		SetRetryMaxWaitTime(retryMaxWaitTime).
		SetRetryAfter(func(c *resty.Client, r *resty.Response) (time.Duration, error) {
			return retryWaitTimeFor(r), nil
		}).
		OnBeforeRequest(func(c *resty.Client, r *resty.Request) error {
			if r != nil {
				tflog.SubsystemInfo(subCtx, "env0_api_client", "Sending request", map[string]any{"method": r.Method, "url": r.URL})
			}

			return nil
		}).
		OnAfterResponse(func(c *resty.Client, r *resty.Response) error {
			tflog.SubsystemInfo(subCtx, "env0_api_client", "Received response", map[string]any{"method": r.Request.Method, "url": r.Request.URL, "status": r.Status()})

			return nil
		}).
		AddRetryCondition(func(r *resty.Response, err error) bool {
			if r == nil {
				// No response. Possibly a networking issue (E.g. DNS lookup failure).
				tflog.SubsystemWarn(subCtx, "env0_api_client", "No response, retrying request")

				return true
			}

			if strings.HasSuffix(r.Request.URL, "/ip-access/check") && r.Request.Attempt >= ipAccessCheckMaxAttempts {
				return false
			}

			// Retry when there's a 5xx error. Otherwise do not retry.
			if r.StatusCode() >= 500 {
				tflog.SubsystemWarn(subCtx, "env0_api_client", "Received a failed response, retrying request", map[string]any{"method": r.Request.Method, "url": r.Request.URL, "status code": r.StatusCode()})

				return true
			}

			// When running integration tests 404 may occur due to "database eventual consistency".
			// Some endpoints answer 404 by design (e.g. /api-keys/oidc-sub for an organization with
			// no OIDC configured, read by every env0_organization data source), so this gets its own
			// small attempt cap rather than the full ladder above.
			if isIntegrationTest && r.StatusCode() == 404 {
				if r.Request.Attempt >= notFoundMaxAttempts {
					return false
				}

				tflog.SubsystemWarn(subCtx, "env0_api_client", "Received a not found response, retrying request", map[string]any{"method": r.Request.Method, "url": r.Request.URL, "attempt": r.Request.Attempt})

				return true
			}

			// Retry on rate limiting (429 Too Many Requests). The client rate limiter pauses this
			// method + path when this response is seen (see http.NewHttpClient), so the
			// backoff below is only the extra wait this specific request takes.
			if r.StatusCode() == nethttp.StatusTooManyRequests {
				tflog.SubsystemWarn(subCtx, "env0_api_client", "Rate limited, retrying request", map[string]any{"method": r.Request.Method, "url": r.Request.URL, "attempt": r.Request.Attempt, "retry after": r.Header().Get("Retry-After")})

				return true
			}

			// An empty list is a legitimate answer for most list endpoints, so this only covers
			// read-after-write lag in the integration tests and gets its own small attempt cap.
			// Sharing the 10-attempt ladder above made every genuinely-empty list (an environment
			// with no variable sets, a project with no environments) cost ~2.5 minutes.
			if r.StatusCode() == 200 && isIntegrationTest && r.String() == "[]" {
				if r.Request.Attempt >= emptyListMaxAttempts {
					return false
				}

				tflog.SubsystemWarn(subCtx, "env0_api_client", "Received an empty list , retrying request", map[string]any{"method": r.Request.Method, "url": r.Request.URL, "attempt": r.Request.Attempt})

				return true
			}

			return false
		})
}

func newRateLimiter(maxRequestsPerMinute int) *ratelimiter.KeyedLimiter {
	return ratelimiter.NewKeyedLimiter(maxRequestsPerMinute, time.Minute,
		http.PerPathRequestLimit(maxRequestsPerMinutePerPath, maxCriticalPathRequestsPerMinute))
}

func configureProvider(version string, p *schema.Provider) schema.ConfigureContextFunc {
	userAgent := p.UserAgent("terraform-provider-env0", version)

	return func(ctx context.Context, d *schema.ResourceData) (any, diag.Diagnostics) {
		apiKey, ok := d.GetOk("api_key")
		if !ok {
			return nil, diag.Diagnostics{diag.Diagnostic{Severity: diag.Error, Detail: `The argument "api_key" is required, but no definition was found.`}}
		}

		apiSecret, ok := d.GetOk("api_secret")
		if !ok {
			return nil, diag.Diagnostics{diag.Diagnostic{Severity: diag.Error, Detail: `The argument "api_secret" is required, but no definition was found.`}}
		}

		httpClient, err := http.NewHttpClient(http.HttpClientConfig{
			ApiKey:      apiKey.(string),
			ApiSecret:   apiSecret.(string),
			ApiEndpoint: d.Get("api_endpoint").(string),
			UserAgent:   userAgent,
			RestClient:  createRestyClient(ctx),
			RateLimiter: newRateLimiter(d.Get("max_requests_per_minute").(int)),
		})
		if err != nil {
			return nil, diag.Diagnostics{diag.Diagnostic{Severity: diag.Error, Summary: err.Error()}}
		}

		apiClient := client.NewApiClient(httpClient, d.Get("organization_id").(string), d.Get("api_endpoint").(string))

		// organizations fetched to cache Auth0 API response.
		if _, err := apiClient.OrganizationId(); err != nil {
			return nil, diag.Diagnostics{diag.Diagnostic{Severity: diag.Error, Summary: err.Error()}}
		}

		return apiClient, nil
	}
}
