package env0

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	defaultDeploymentTimeout = 30 * time.Minute
	deploymentWaitingForUser = "WAITING_FOR_USER"
)

const (
	environmentStatusInactive      = "INACTIVE"
	environmentStatusNeverDeployed = "NEVER_DEPLOYED"
)

// stripIsRequired removes the deprecated is_required field from configuration changes
// so it is not sent to the server (ENG-1345).
func stripIsRequired(changes client.ConfigurationChanges) client.ConfigurationChanges {
	for i := range changes {
		changes[i].IsRequired = nil
	}

	return changes
}

type SubEnvironment struct {
	Id                       string
	Alias                    string
	Revision                 string
	Workflow                 string
	Workspace                string
	Configuration            client.ConfigurationChanges `tfschema:"-"`
	ApprovePlanAutomatically bool
}

func getSubEnvironments(d *schema.ResourceData) ([]SubEnvironment, error) {
	isubEnvironments, ok := d.GetOk("sub_environment_configuration")
	if !ok {
		return nil, nil
	}

	numberOfSubEnvironments := len(isubEnvironments.([]any))

	subEnvironments := []SubEnvironment{}

	for i := range numberOfSubEnvironments {
		prefix := fmt.Sprintf("sub_environment_configuration.%d", i)

		var subEnvironment SubEnvironment

		if err := readResourceDataEx(prefix, &subEnvironment, d); err != nil {
			return nil, err
		}

		configurationPrefix := prefix + ".configuration"
		if configuration, ok := d.GetOk(configurationPrefix); ok {
			subEnvironment.Configuration = stripIsRequired(getConfigurationVariablesFromSchema(configuration.([]any)))

			for i := range subEnvironment.Configuration {
				subEnvironment.Configuration[i].Scope = client.ScopeEnvironment
			}
		}

		subEnvironments = append(subEnvironments, subEnvironment)
	}

	return subEnvironments, nil
}

func isTemplateless(d *schema.ResourceData) bool {
	_, ok := d.GetOk("without_template_settings.0")

	return ok
}

func resourceEnvironment() *schema.Resource {
	configurationSchema := &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Description: "variable name",
				Required:    true,
			},
			"value": {
				Type:        schema.TypeString,
				Description: "variable value",
				Required:    true,
			},
			"type": {
				Type:        schema.TypeString,
				Description: "variable type (allowed values are: terraform, environment)",
				Default:     client.ENVIRONMENT,
				Optional:    true,
				ValidateFunc: func(val any, key string) (warns []string, errs []error) {
					value := val.(string)
					if value != client.ENVIRONMENT && value != client.TERRAFORM {
						errs = append(errs, fmt.Errorf("%q can be either \"environment\" or \"terraform\", got: %q", key, value))
					}

					return
				},
			},
			"description": {
				Type:        schema.TypeString,
				Description: "description for the variable",
				Optional:    true,
			},
			"is_sensitive": {
				Type:        schema.TypeBool,
				Description: "should the variable value be hidden",
				Optional:    true,
				Default:     false,
			},
			"schema_type": {
				Type:        schema.TypeString,
				Description: "the type the variable",
				Optional:    true,
				Default:     "string",
			},
			"schema_enum": {
				Type:        schema.TypeList,
				Description: "a list of possible variable values",
				Optional:    true,
				Elem: &schema.Schema{
					Type:        schema.TypeString,
					Description: "name to give the configuration variable",
				},
			},
			"schema_format": {
				Type:         schema.TypeString,
				Description:  "the variable format",
				Default:      "",
				Optional:     true,
				ValidateFunc: ValidateConfigurationPropertySchema,
			},
			"is_read_only": {
				Type:        schema.TypeBool,
				Description: "is the variable read only",
				Optional:    true,
				Default:     false,
			},
			"is_required": {
				Type:        schema.TypeBool,
				Description: "is the variable required",
				Optional:    true,
				Default:     false,
				Deprecated:  "is_required is deprecated and will be removed in a future version. It has no effect in the configuration block context since the value is already supplied.",
				DiffSuppressFunc: func(_, _, _ string, _ *schema.ResourceData) bool {
					return true
				},
			},
			"regex": {
				Type:        schema.TypeString,
				Description: "the value of this variable must match provided regular expression (enforced only in env0 UI)",
				Optional:    true,
			},
		},
	}

	return &schema.Resource{
		Description: "An env0 environment. Updates run as several env0 API calls in a fixed order and do not wait for the deployment they trigger; see 'Update behavior' below.",

		CreateContext: resourceEnvironmentCreate,
		ReadContext:   resourceEnvironmentRead,
		UpdateContext: resourceEnvironmentUpdate,
		DeleteContext: resourceEnvironmentDelete,

		CustomizeDiff: resourceEnvironmentCustomizeDiff,

		Importer: &schema.ResourceImporter{StateContext: resourceEnvironmentImport},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(defaultDeploymentTimeout),
			Update: schema.DefaultTimeout(defaultDeploymentTimeout),
			Delete: schema.DefaultTimeout(defaultDeploymentTimeout),
		},

		Schema: map[string]*schema.Schema{
			"id": {
				Type:        schema.TypeString,
				Description: "the environment's id",
				Optional:    true,
				Computed:    true,
			},
			"name": {
				Type:        schema.TypeString,
				Description: "the environment's name",
				Required:    true,
			},
			"project_id": {
				Type:        schema.TypeString,
				Description: "project id of the environment. Changing it moves the environment to the other project in place, with no redeploy. The template must already be assigned to the target project when the apply starts, so add the 'env0_template_project_assignment' and apply it before the one that moves the environment. Project-level credentials and project-scoped variables of the old project stop applying and the target project's apply instead, and the environment's outputs, drift causes and cost records are re-keyed to the target project. Environments with a local backend cannot be moved",
				Required:    true,
			},
			"template_id": {
				Type:         schema.TypeString,
				Description:  "the template id the environment is to be created from.\nImportant note: the template must first be assigned to the same project as the environment (project_id). Use 'env0_template_project_assignment' to assign the template to the project. In addition, be sure to leverage 'depends_on' if applicable. Please note that changing this attribute will require environment redeploy, so it fails the plan while 'prevent_auto_deploy' is true",
				Optional:     true,
				ExactlyOneOf: []string{"without_template_settings", "template_id"},
			},
			"workspace": {
				Type:        schema.TypeString,
				Description: "the terraform workspace name of the environment. Note: modifying this field destroys the current environment and creates a new one, so 'force_destroy' must already be true in the state unless 'removal_strategy' is 'mark_as_archived'. Set 'wait_for_destroy' to true when changing this field so the new environment is created only after the old one is destroyed",
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
			},
			"revision": {
				Type:          schema.TypeString,
				Description:   "the revision the environment is to be run against. Please note that changing this attribute will require environment redeploy",
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"without_template_settings"},
			},
			"run_plan_on_pull_requests": {
				Type:        schema.TypeBool,
				Description: "should run terraform plan on pull requests creations.\nIf true must specify one of the following - 'github_installation_id' if using GitHub, 'gitlab_project_id' and 'token_id' if using GitLab, or 'bitbucket_client_key' if using BitBucket.",
				Optional:    true,
			},
			"approve_plan_automatically": {
				Type:        schema.TypeBool,
				Description: "should deployments be approved automatically. When set to false, any deployment that modifies resources (apply or destroy) waits for manual approval in the env0 UI after the plan, before the apply runs",
				Optional:    true,
			},
			"deploy_on_push": {
				Type:        schema.TypeBool,
				Description: "should run terraform deploy on push events.\nIf true must specify one of the following - 'github_installation_id' if using GitHub, 'gitlab_project_id' and 'token_id' if using GitLab, or 'bitbucket_client_key' if using BitBucket.",
				Optional:    true,
			},
			"auto_deploy_on_path_changes_only": {
				Type:        schema.TypeBool,
				Description: "redeploy only on path changes only",
				Optional:    true,
			},
			"auto_deploy_by_custom_glob": {
				Type:         schema.TypeString,
				Description:  "redeploy on file filter pattern.\nWhen used 'auto_deploy_on_path_changes_only' must be configured to true and 'deploy_on_push' or 'run_plan_on_pull_requests' must be configured to true.",
				Optional:     true,
				RequiredWith: []string{"auto_deploy_on_path_changes_only"},
			},
			"deployment_id": {
				Type:        schema.TypeString,
				Description: "id of the last deployment",
				Computed:    true,
			},
			"tags": {
				Type:        schema.TypeMap,
				Description: "the environment's tags. Keys and values may contain letters, digits, spaces and the characters _ . : / + - @ (up to 50 key-value pairs).\nA key may hold several values - join them with a comma and no space (for example: \"eng,payments\").",
				Optional:    true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				ValidateDiagFunc: ValidateTags,
			},
			"output": {
				Type:        schema.TypeString,
				Description: "the deployment log output. Returns a json string. It can be either a map of key-value, or an array of (in case of Terragrunt run-all) of moduleName and a map of key-value. Note: if the deployment is still in progress returns 'null'",
				Computed:    true,
				Optional:    true,
			},
			"ttl": {
				Type:        schema.TypeString,
				Description: "the date the environment should be destroyed at (iso format). omitting this attribute will result in infinite ttl.",
				Optional:    true,
				ValidateFunc: func(val any, key string) (warns []string, errs []error) {
					utcPattern := `\d{4}-[01]\d-[0-3]\dT[0-2]\d:[0-5]\d`
					ttl := val.(string)

					matched, err := regexp.MatchString(utcPattern, ttl)
					if !matched || err != nil {
						errs = append(errs, fmt.Errorf("%q must be of iso format (for example: \"2021-12-13T10:00:00Z\"), got: %q", key, ttl))
					}

					return
				},
			},
			"force_destroy": {
				Type:        schema.TypeBool,
				Description: "Destroy safeguard. Must be enabled before delete/destroy. It is read from the state and not from the configuration, so enabling it in the same apply that removes the environment passes the plan and then fails at the destroy step. Set it to 'true' and apply once, before removing the resource",
				Optional:    true,
			},
			"is_remote_backend": {
				Type:        schema.TypeBool,
				Description: "should use remote backend",
				Optional:    true,
			},
			"prevent_auto_deploy": {
				Type:        schema.TypeBool,
				Description: "use this flag to prevent the provider from triggering a deployment (run) when the environment is created or updated. On update, changes to 'configuration', 'sub_environment_configuration' variables and 'variable_sets' are still saved to env0 without a deployment. env0 runs the template and revision of the environment's last deployment, so only a deployment applies a change to them. A 'template_id' change fails the plan while this is true: set this to false in the same apply to deploy the new template, then set it back to true. 'terraform destroy' plans the configuration first, so it fails the same way: set 'template_id' back, or run it with '-refresh=false'. A 'revision' change is only saved to the state: it takes effect when the provider next deploys (with this set to false), or when you choose that revision in a deployment you start in env0",
				Optional:    true,
			},
			"terragrunt_working_directory": {
				Type:        schema.TypeString,
				Description: "The working directory path to be used by a Terragrunt template. If left empty '/' is used. Note: modifying this field destroys the current environment and creates a new one, so 'force_destroy' must already be true in the state unless 'removal_strategy' is 'mark_as_archived'. Set 'wait_for_destroy' to true when changing this field so the new environment is created only after the old one is destroyed",
				ForceNew:    true,
				Optional:    true,
			},
			"vcs_commands_alias": {
				Type:        schema.TypeString,
				Description: "set an alias for this environment in favor of running VCS commands using PR comments against it. Additional details: https://docs.env0.com/docs/plan-and-apply-from-pr-comments",
				Optional:    true,
			},
			"vcs_pr_comments_enabled": {
				Type:        schema.TypeBool,
				Description: "set to 'true' to enable running VCS PR plan/apply commands using PR comments. This can be set to 'true' (enabled) without setting alias in 'vcs_commands_alias'. Additional details: https://docs.env0.com/docs/plan-and-apply-from-pr-comments#configuration",
				Optional:    true,
			},
			"is_inactive": {
				Type:        schema.TypeBool,
				Description: "If 'true', it marks the environment as inactive. It can be re-activated by setting it to 'false' or removing this field. Note: it's not allowed to create an inactive environment",
				Default:     false,
				Optional:    true,
			},
			"configuration": {
				Type:        schema.TypeList,
				Description: "terraform and environment variables for the environment. Note: do not use with 'env0_configuration_variable' resource",
				Optional:    true,
				Elem:        configurationSchema,
			},
			"without_template_settings": {
				Type:         schema.TypeList,
				Description:  "settings for creating an environment without a template",
				Optional:     true,
				MinItems:     1,
				MaxItems:     1,
				ExactlyOneOf: []string{"without_template_settings", "template_id"},
				Elem: &schema.Resource{
					Schema: getTemplateSchema("without_template_settings.0."),
				},
			},
			"sub_environment_configuration": {
				Type:        schema.TypeList,
				Description: "the subenvironments for a workflow environment. Template type must be 'workflow'. Must match the configuration as defined in 'env0.workflow.yml'. Fields that also exist in 'env0.workflow.yml' do not always behave the same way: see https://docs.envzero.com/guides/admin-guide/workflows/terraform-provider-sub-environment-settings for where each field is stored, which deployments honor it and which surface wins",
				Optional:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Description: "the id of the sub environment",
							Computed:    true,
						},
						"alias": {
							Type:        schema.TypeString,
							Description: "sub environment alias name",
							Required:    true,
						},
						"revision": {
							Type:        schema.TypeString,
							Description: "sub environment revision. Applies only to the deployments the provider triggers; every other deployment uses the 'revision' in 'env0.workflow.yml'",
							Optional:    true,
							Deprecated:  "remove this field and set 'revision' in 'env0.workflow.yml' instead. While set, it still overrides the file on deployments the provider triggers. It will be removed in the future",
						},
						"workspace": {
							Type:        schema.TypeString,
							Description: "sub environment workspace. Used only when env0 creates the sub environment, where it overrides the 'workspace' in 'env0.workflow.yml'. Changing it afterwards does not change the workspace; it triggers a deployment unless 'prevent_auto_deploy' is true",
							Optional:    true,
						},
						"configuration": {
							Type:        schema.TypeList,
							Description: "sub environment configuration variables. Stored as environment-scoped variables on the sub environment and read back into the state. Sensitive values are redacted by the API, so the state value is kept and a secret changed outside Terraform is not detected. Note: do not use with 'env0_configuration_variable' resource",
							Optional:    true,
							Elem:        configurationSchema,
						},
						"approve_plan_automatically": {
							Type:        schema.TypeBool,
							Description: "when 'true' (default) plans are approved automatically, otherwise ('false') deployments require manual approval. Sent only with deployments the provider triggers (and on create with 'prevent_auto_deploy'), where it takes precedence over 'requiresApproval' in 'env0.workflow.yml', and saved on the sub environment as its approval setting. Other deployments use their own request value if set (deploy dialog or API), then 'requiresApproval' from 'env0.workflow.yml', then the saved setting. Not read back into the state, and not sent on updates when 'prevent_auto_deploy' is true. To require approval regardless of the trigger, set this to 'false' and 'requiresApproval: true' in 'env0.workflow.yml'",
							Optional:    true,
							Default:     true,
						},
					},
				},
			},
			"drift_detection_cron": {
				Type:             schema.TypeString,
				Description:      "cron expression for scheduled drift detection of the environment (cannot be used with resource_drift_detection resource)",
				Optional:         true,
				ValidateDiagFunc: ValidateCronExpression,
			},
			"is_remote_apply_enabled": {
				Type:        schema.TypeBool,
				Description: "enables remote apply when set to true (defaults to false). Can only be enabled when is_remote_backend and approve_plan_automatically are enabled",
				Optional:    true,
				Default:     false,
			},
			"removal_strategy": {
				Type:             schema.TypeString,
				Description:      "by default when removing an environment, it gets destroyed. Setting this value to 'mark_as_archived' will force the environment to be archived instead of tying to destroy it ('Mark as inactive' in the UI)",
				Optional:         true,
				Default:          "destroy",
				ValidateDiagFunc: NewStringInValidator([]string{"destroy", "mark_as_archived"}),
			},
			"k8s_namespace": {
				Type:        schema.TypeString,
				Description: "kubernetes (or helm) namespace to be used. If modified deletes current environment and creates a new one, so 'force_destroy' must already be true in the state unless 'removal_strategy' is 'mark_as_archived'. Set 'wait_for_destroy' to true when changing this field so the new environment is created only after the old one is destroyed",
				Optional:    true,
				ForceNew:    true,
			},
			"variable_sets": {
				Type:        schema.TypeList,
				Description: "a list of IDs of variable sets to assign to this environment. Note: must not be used with 'env0_variable_set_assignment'. When not set (or set to an empty list), the provider does not manage the environment's variable sets: sets assigned outside Terraform are neither read nor removed. After an import, a configured 'variable_sets' plans one update, even when the sets are already assigned: it redeploys the environment unless 'prevent_auto_deploy' is true",
				Optional:    true,
				Elem: &schema.Schema{
					Type:        schema.TypeString,
					Description: "variable set id",
				},
			},
			"wait_for_destroy": {
				Type:        schema.TypeBool,
				Description: "(experimental) wait for the destroy to finish (environment status 'INACTIVE'), bounded by the 'delete' timeout of the 'timeouts' block (default 30 minutes). A destroy that requires approval keeps waiting until it is approved in env0; on timeout the error links to the waiting deployment and the environment stays in the state. Set to true when changing 'workspace', 'terragrunt_working_directory' or 'k8s_namespace', so the replacement environment is created only after the old one is destroyed.",
				Default:     false,
				Optional:    true,
			},
			"wait_for_deployment": {
				Type:        schema.TypeBool,
				Description: "(Important note: this option is experimental, please report any issues found). Waits for deployments triggered by the provider on create and update to finish before returning, so 'output' holds real values in the same apply. A deployment that is waiting for approval in the env0 UI is reported as a warning and does not block. A failed or timed-out deployment fails the apply; on create, 'force_destroy' is additionally stored as 'true' in the state so the tainted environment can be replaced by the next apply. After a failed update the state keeps the new 'revision' and 'configuration' while env0 still runs the old ones - the next plan re-diffs and retries. The wait is bounded by the 'create' and 'update' timeouts of the 'timeouts' block (defaults to 30 minutes).",
				Default:     false,
				Optional:    true,
			},
		},
	}
}

var environmentForceNewFields = []string{"workspace", "terragrunt_working_directory", "k8s_namespace"}

func resourceEnvironmentCustomizeDiff(_ context.Context, d *schema.ResourceDiff, meta any) error {
	if err := validateReplaceIsAllowed(d); err != nil {
		return err
	}

	if err := validateTemplateChangeIsDeployed(d); err != nil {
		return err
	}

	return validateMoveIsAllowed(d, meta.(client.ApiClientInterface))
}

// env0 runs the template of the environment's last deployment, so only a deployment applies a
// "template_id" change. With "prevent_auto_deploy" the provider does not deploy, and the change
// would reach the state while env0 keeps running the old template. The new value of
// "prevent_auto_deploy" is checked, so turning it off in the same apply deploys the new template.
func validateTemplateChangeIsDeployed(d *schema.ResourceDiff) error {
	if d.Id() == "" || !d.HasChange("template_id") {
		return nil
	}

	// Not known until apply, where the plan is made again and this check runs on the known value.
	if !d.NewValueKnown("template_id") {
		return nil
	}

	// GetOk on "without_template_settings.0" reports a block that is not set, because of the
	// defaults in its schema, so check the length of the list.
	if settings, _ := d.Get("without_template_settings").([]any); len(settings) > 0 {
		return nil
	}

	if preventAutoDeploy, _ := d.Get("prevent_auto_deploy").(bool); !preventAutoDeploy {
		return nil
	}

	return errors.New("template_id is applied by a deployment, and prevent_auto_deploy is true. Set prevent_auto_deploy to false in the same apply to deploy the new template, then set it back to true")
}

// Delete runs against prior state, so the removal strategy and the safeguard are read from there
// rather than from the new configuration.
func validateReplaceIsAllowed(d *schema.ResourceDiff) error {
	if d.Id() == "" || !d.HasChanges(environmentForceNewFields...) {
		return nil
	}

	if removalStrategy, _ := d.GetChange("removal_strategy"); removalStrategy.(string) == "mark_as_archived" {
		return nil
	}

	if forceDestroy, _ := d.GetChange("force_destroy"); forceDestroy.(bool) {
		return nil
	}

	return fmt.Errorf(`changing %s replaces the environment, which destroys it first. "force_destroy" must already be true in the state: set it and apply once before changing these fields`,
		strings.Join(environmentForceNewFields, ", "))
}

// Changing "project_id" moves the environment. The server's move preconditions are not visible in
// the diff, so read the environment to check the ones a plan can.
func validateMoveIsAllowed(d *schema.ResourceDiff, apiClient client.ApiClientInterface) error {
	if d.Id() == "" || !d.HasChange("project_id") {
		return nil
	}

	targetProjectId, ok := d.GetOk("project_id")
	// Empty also means the target is not known yet at plan time.
	if !ok {
		return nil
	}

	environment, err := apiClient.Environment(d.Id())
	if err != nil {
		return fmt.Errorf("could not get environment '%s': %w", d.Id(), err)
	}

	// Only reachable when the plan skipped the refresh; the server 400s on a no-op move.
	if environment.ProjectId == targetProjectId.(string) {
		return fmt.Errorf("the environment is already in project '%s'", targetProjectId)
	}

	if strings.Contains(environment.Status, "IN_PROGRESS") || environment.Status == "ABORTING" {
		return fmt.Errorf("cannot move an environment while a deployment is in progress (status '%s')", environment.Status)
	}

	// A templateless environment owns a single-use template, kept under
	// "without_template_settings.0.id", that no assignment applies to.
	templateId, ok := d.GetOk("template_id")
	if !ok {
		return nil
	}

	template, err := apiClient.Template(templateId.(string))
	if err != nil {
		return fmt.Errorf("could not get template '%s': %w", templateId, err)
	}

	return validateTemplateProjectAssignment(d, &template)
}

func setEnvironmentSchema(ctx context.Context, d *schema.ResourceData, environment client.Environment, configurationVariables client.ConfigurationChanges, variableSetsIds []string) error {
	// Some of the fields can be inherited from the project. Ignore them if not explicitly set.
	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if _, exists := d.GetOkExists("auto_deploy_on_path_changes_only"); !exists {
		environment.AutoDeployOnPathChangesOnly = nil
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if _, exists := d.GetOkExists("deploy_on_push"); !exists {
		environment.ContinuousDeployment = nil
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if _, exists := d.GetOkExists("run_plan_on_pull_requests"); !exists {
		environment.PullRequestPlanDeployments = nil
	}

	if _, ok := d.GetOk("ttl"); !ok {
		environment.LifespanEndAt = ""
	}

	if err := writeResourceData(&environment, d); err != nil {
		return fmt.Errorf("schema resource data serialization failed: %w", err)
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if _, exists := d.GetOkExists("vcs_pr_comments_enabled"); !exists {
		// VcsPrCommentsEnabled may have been "forced" to be 'true', ignore any drifts if not explicitly configured in the environment resource.
	} else {
		d.Set("vcs_pr_comments_enabled", environment.VcsPrCommentsEnabled)
	}

	if !isTemplateless(d) {
		// When prevent_auto_deploy is set the provider never queues a deployment, so revision and
		// template_id are managed declaratively in Terraform (a template_id change is rejected at
		// plan, see validateTemplateChangeIsDeployed).
		// Overwriting them from the latest deployment log would otherwise cause perpetual drift.
		// Trade-off (by design): genuine external changes to these fields are not detected, and a
		// revision change is kept in state but only takes effect on the provider's next deployment.
		// setEnvironmentSchema is shared with the environment data source (which has no
		// prevent_auto_deploy field) - the comma-ok assertion safely defaults it to false there.
		preventAutoDeploy, _ := d.Get("prevent_auto_deploy").(bool)
		if environment.LatestDeploymentLog.BlueprintId != "" && !preventAutoDeploy {
			d.Set("template_id", environment.LatestDeploymentLog.BlueprintId)
			d.Set("revision", environment.LatestDeploymentLog.BlueprintRevision)
		}
	} else if environment.BlueprintId != "" || environment.LatestDeploymentLog.BlueprintId != "" {
		settings := d.Get("without_template_settings").([]any)
		elem := settings[0].(map[string]any)

		if environment.BlueprintId != "" {
			elem["id"] = environment.BlueprintId
		} else {
			elem["id"] = environment.LatestDeploymentLog.BlueprintId
		}

		d.Set("without_template_settings", settings)
	}

	setEnvironmentOutput(d, environment)

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if _, exists := d.GetOkExists("approve_plan_automatically"); exists && environment.RequiresApproval != nil {
		d.Set("approve_plan_automatically", !*environment.RequiresApproval)
	}

	if environment.LatestDeploymentLog.WorkflowFile != nil && len(environment.LatestDeploymentLog.WorkflowFile.Environments) > 0 {
		iSubEnvironments, ok := d.GetOk("sub_environment_configuration")

		if ok {
			var newSubEnvironments []any

			for i, iSubEnvironment := range iSubEnvironments.([]any) {
				subEnvironment := iSubEnvironment.(map[string]any)

				alias := d.Get(fmt.Sprintf("sub_environment_configuration.%d.alias", i)).(string)

				// The id in state is positional. Clear it, so an alias that is not in the workflow file
				// does not keep the id of the block that was at this index before.
				subEnvironment["id"] = ""

				workkflowSubEnvironment, ok := environment.LatestDeploymentLog.WorkflowFile.Environments[alias]
				if ok {
					subEnvironment["id"] = workkflowSubEnvironment.EnvironmentId
				}

				newSubEnvironments = append(newSubEnvironments, subEnvironment)
			}

			d.Set("sub_environment_configuration", newSubEnvironments)
		}
	}

	d.Set("tags", tagsToSchema(environment.Tags))

	setEnvironmentConfigurationSchema(ctx, d, configurationVariables)

	if d.Get("variable_sets") != nil {
		// To avoid drifts keep the schema order as much as possible.
		variableSetsFromSchema := getEnvironmentVariableSetIdsFromSchema(d)
		sortedVariablesSet := []string{}

		for _, schemav := range variableSetsFromSchema {
			if slices.Contains(variableSetsIds, schemav) {
				sortedVariablesSet = append(sortedVariablesSet, schemav)
			}
		}

		for _, newv := range variableSetsIds {
			found := slices.Contains(sortedVariablesSet, newv)

			if !found {
				sortedVariablesSet = append(sortedVariablesSet, newv)
			}
		}

		d.Set("variable_sets", sortedVariablesSet)
	}

	return nil
}

func setEnvironmentOutput(d *schema.ResourceData, environment client.Environment) {
	if len(environment.LatestDeploymentLog.Output) == 0 {
		d.Set("output", "null")
	} else {
		d.Set("output", string(environment.LatestDeploymentLog.Output))
	}
}

func tagsToSchema(tags client.EnvironmentTags) map[string]any {
	res := map[string]any{}

	for key, values := range tags {
		res[key] = strings.Join(values, ",")
	}

	return res
}

func getTagsFromSchema(d *schema.ResourceData) client.EnvironmentTags {
	tags := client.EnvironmentTags{}

	for key, value := range d.Get("tags").(map[string]any) {
		tags[key] = strings.Split(value.(string), ",")
	}

	return tags
}

func createVariable(configurationVariable *client.ConfigurationVariable) any {
	variable := make(map[string]any)

	variable["name"] = configurationVariable.Name
	variable["value"] = configurationVariable.Value

	if configurationVariable.Type == nil || *configurationVariable.Type == 0 {
		variable["type"] = client.ENVIRONMENT
	} else {
		variable["type"] = client.TERRAFORM
	}

	if configurationVariable.Description != "" {
		variable["description"] = configurationVariable.Description
	}

	if configurationVariable.Regex != "" {
		variable["regex"] = configurationVariable.Regex
	}

	if configurationVariable.IsSensitive != nil {
		variable["is_sensitive"] = configurationVariable.IsSensitive
	}

	if configurationVariable.IsReadOnly != nil {
		variable["is_read_only"] = configurationVariable.IsReadOnly
	}

	// is_required is deprecated (ENG-1345) - do not read from API to avoid drift,
	// since it is no longer sent to the server.

	if configurationVariable.Schema != nil {
		variable["schema_type"] = configurationVariable.Schema.Type
		variable["schema_enum"] = configurationVariable.Schema.Enum
		variable["schema_format"] = configurationVariable.Schema.Format
	}

	return variable
}

// Both *schema.ResourceData and *schema.ResourceDiff satisfy this, so create and plan share the rule.
type projectIdGetter interface {
	GetOk(key string) (any, bool)
}

// Validate that the template is assigned to the "project_id".
func validateTemplateProjectAssignment(d projectIdGetter, template *client.Template) error {
	value, _ := d.GetOk("project_id")
	projectId, _ := value.(string)

	if projectId != template.ProjectId && !stringInSlice(projectId, template.ProjectIds) {
		return fmt.Errorf("template is not assigned to project '%s': assign it with 'env0_template_project_assignment'", projectId)
	}

	return nil
}

func createEnvironmentWithTemplate(d *schema.ResourceData, apiClient client.ApiClientInterface) (client.Environment, client.EnvironmentCreate, diag.Diagnostics) {
	templateId := d.Get("template_id").(string)

	template, err := apiClient.Template(templateId)
	if err != nil {
		return client.Environment{}, client.EnvironmentCreate{}, diag.Errorf("could not get template: %v", err)
	}

	if err := validateTemplateProjectAssignment(d, &template); err != nil {
		return client.Environment{}, client.EnvironmentCreate{}, diag.Errorf("could not create environment: %v", err)
	}

	environmentPayload, diagError := getCreatePayload(d, apiClient, template.Type)
	if diagError != nil {
		return client.Environment{}, client.EnvironmentCreate{}, diagError
	}

	environment, err := apiClient.EnvironmentCreate(environmentPayload)
	if err != nil {
		return client.Environment{}, client.EnvironmentCreate{}, diag.Errorf("could not create environment: %v", err)
	}

	return environment, environmentPayload, nil
}

func createEnvironmentWithoutTemplate(d *schema.ResourceData, apiClient client.ApiClientInterface) (client.Environment, client.EnvironmentCreate, diag.Diagnostics) {
	templatePayload, diagError := templateCreatePayloadFromParameters("without_template_settings.0", d)
	if diagError != nil {
		return client.Environment{}, client.EnvironmentCreate{}, diagError
	}

	environmentPayload, diagError := getCreatePayload(d, apiClient, templatePayload.Type)
	if diagError != nil {
		return client.Environment{}, client.EnvironmentCreate{}, diagError
	}

	payload := client.EnvironmentCreateWithoutTemplate{
		EnvironmentCreate: environmentPayload,
		TemplateCreate:    templatePayload,
	}

	// Note: the blueprint id field of the environment is returned only during creation of a template without environment.
	// Afterward, it will be omitted from future response.
	// setEnvironmentSchema() sets the blueprint id in the resource (under "without_template_settings.0.id").
	environment, err := apiClient.EnvironmentCreateWithoutTemplate(payload)
	if err != nil {
		return client.Environment{}, client.EnvironmentCreate{}, diag.Errorf("could not create environment: %v", err)
	}

	return environment, environmentPayload, nil
}

func resourceEnvironmentCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	if d.Get("is_inactive").(bool) {
		return diag.Errorf("cannot create an inactive environment (remove 'is_inactive' or set it to 'false')")
	}

	var environment client.Environment

	var environmentPayload client.EnvironmentCreate

	var diagError diag.Diagnostics

	if !isTemplateless(d) {
		environment, environmentPayload, diagError = createEnvironmentWithTemplate(d, apiClient)
	} else {
		environment, environmentPayload, diagError = createEnvironmentWithoutTemplate(d, apiClient)
	}

	if diagError != nil {
		return diagError
	}

	environmentConfigurationVariables := client.ConfigurationChanges{}
	if environmentPayload.ConfigurationChanges != nil {
		environmentConfigurationVariables = *environmentPayload.ConfigurationChanges
	}

	d.SetId(environment.Id)
	d.Set("deployment_id", environment.LatestDeploymentLogId)

	var environmentVariableSetIds []string
	if environmentPayload.ConfigurationSetChanges != nil {
		environmentVariableSetIds = environmentPayload.ConfigurationSetChanges.Assign
	}

	if err := setEnvironmentSchema(ctx, d, environment, environmentConfigurationVariables, environmentVariableSetIds); err != nil {
		return diag.FromErr(err)
	}

	if !d.Get("wait_for_deployment").(bool) || d.Get("prevent_auto_deploy").(bool) || environment.LatestDeploymentLogId == "" {
		return nil
	}

	diags := awaitDeployment(ctx, d, apiClient, environment.LatestDeploymentLogId, schema.TimeoutCreate)
	if diags.HasError() {
		// Terraform taints the resource and the next apply replaces it. That replace runs Delete, which
		// reads force_destroy from prior state and never sees the configuration, so lift it here.
		d.Set("force_destroy", true)
	}

	return diags
}

func getManagedEnvironmentConfigurationFromApi(d *schema.ResourceData, apiClient client.ApiClientInterface, scope client.Scope, environmentId string) ([]client.ConfigurationVariable, error) {
	if _, managed := d.GetOk("configuration"); !managed {
		return nil, nil
	}

	return apiClient.ConfigurationVariablesByScope(scope, environmentId)
}

func getEnvironmentVariableSetIdsFromApi(d *schema.ResourceData, apiClient client.ApiClientInterface) ([]string, error) {
	environmentVariableSets, err := apiClient.ConfigurationSetsAssignments(strings.ToUpper(client.ENVIRONMENT), d.Id())
	if err != nil {
		return nil, err
	}

	var environmentVariableSetIds []string

	for _, variableSet := range environmentVariableSets {
		if variableSet.AssignmentScope == client.ENVIRONMENT {
			environmentVariableSetIds = append(environmentVariableSetIds, variableSet.Id)
		}
	}

	return environmentVariableSetIds, nil
}

func getManagedEnvironmentVariableSetIdsFromApi(d *schema.ResourceData, apiClient client.ApiClientInterface) ([]string, error) {
	if _, managed := d.GetOk("variable_sets"); !managed {
		return nil, nil
	}

	return getEnvironmentVariableSetIdsFromApi(d, apiClient)
}

func resourceEnvironmentRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	environment, err := apiClient.Environment(d.Id())
	if err != nil {
		return ResourceGetFailure(ctx, "environment", d, err)
	}

	scope := client.ScopeEnvironment
	if _, ok := d.GetOk("sub_environment_configuration"); ok {
		scope = client.ScopeWorkflow
	}

	environmentConfigurationVariables, err := getManagedEnvironmentConfigurationFromApi(d, apiClient, scope, environment.Id)
	if err != nil {
		return diag.Errorf("could not get environment configuration variables: %v", err)
	}

	environmentVariableSetIds, err := getManagedEnvironmentVariableSetIdsFromApi(d, apiClient)
	if err != nil {
		return diag.Errorf("could not get environment variable sets: %v", err)
	}

	if err := setEnvironmentSchema(ctx, d, environment, environmentConfigurationVariables, environmentVariableSetIds); err != nil {
		return diag.FromErr(err)
	}

	d.Set("is_inactive", false)

	if environment.IsArchived != nil {
		d.Set("is_inactive", *environment.IsArchived)
	}

	if err := setSubEnvironmentSchema(d, apiClient); err != nil {
		return diag.Errorf("could not set sub environment schema: %v", err)
	}

	if isTemplateless(d) {
		// environment with no template.
		templateId := d.Get("without_template_settings.0.id").(string)

		template, err := apiClient.Template(templateId)
		if err != nil {
			return diag.Errorf("could not get template: %v", err)
		}

		if err := templateRead("without_template_settings", template, d); err != nil {
			return diag.Errorf("schema resource data serialization failed: %v", err)
		}
	}

	return nil
}

func setSubEnvironmentSchema(d *schema.ResourceData, apiClient client.ApiClientInterface) error {
	iSubEnvironments, ok := d.GetOk("sub_environment_configuration")
	if !ok {
		return nil
	}

	subEnvironmentsList := iSubEnvironments.([]any)
	newSubEnvironments := make([]any, 0, len(subEnvironmentsList))

	for _, iSubEnvironment := range subEnvironmentsList {
		subEnvironment := iSubEnvironment.(map[string]any)

		subEnvId, _ := subEnvironment["id"].(string)
		if subEnvId == "" {
			newSubEnvironments = append(newSubEnvironments, subEnvironment)
			continue
		}

		remoteVariables, err := apiClient.ConfigurationVariablesByScope(client.ScopeEnvironment, subEnvId)
		if err != nil {
			return fmt.Errorf("could not fetch environment configuration variables for sub environment %s: %w", subEnvId, err)
		}

		stateVariables, _ := subEnvironment["configuration"].([]any)
		subEnvironment["configuration"] = mergeSubEnvironmentConfiguration(stateVariables, remoteVariables)
		newSubEnvironments = append(newSubEnvironments, subEnvironment)
	}

	d.Set("sub_environment_configuration", newSubEnvironments)

	return nil
}

// API returns a redacted value for sensitive variables, so the schema value is kept.
// Consequence: remote value edits on sensitive variables are not detected — comparing values
// would reintroduce the perpetual drift this function exists to fix.
func mergeSubEnvironmentConfiguration(stateVariables []any, remoteVariables client.ConfigurationChanges) []any {
	merged := make([]any, 0, len(stateVariables))

	for _, ivariable := range stateVariables {
		variable := ivariable.(map[string]any)
		schemaIsSensitive, _ := variable["is_sensitive"].(bool)

		for i := range remoteVariables {
			remote := &remoteVariables[i]
			if !matchesStateVariable(*remote, variable) {
				continue
			}

			newVariable := createVariable(remote).(map[string]any)

			remoteIsSensitive := remote.IsSensitive != nil && *remote.IsSensitive
			if remoteIsSensitive || schemaIsSensitive {
				newVariable["value"] = variable["value"]
			}

			merged = append(merged, newVariable)

			break
		}
	}

	for _, remote := range remoteVariables {
		found := slices.ContainsFunc(stateVariables, func(ivariable any) bool {
			return matchesStateVariable(remote, ivariable.(map[string]any))
		})

		if !found {
			merged = append(merged, createVariable(&remote))
		}
	}

	return merged
}

func resourceEnvironmentUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	if d.HasChange("project_id") {
		newProjectId := d.Get("project_id").(string)
		if err := apiClient.EnvironmentMove(d.Id(), newProjectId); err != nil {
			return diag.Errorf("failed to move environment to project id '%s': %s", newProjectId, err)
		}
	}

	if shouldUpdateTemplate(d) {
		if err := updateTemplate(d, apiClient); err != nil {
			return err
		}
	}

	if shouldUpdate(d) {
		if err := update(d, apiClient); err != nil {
			return err
		}
	}

	if shouldUpdateTTL(d) {
		if err := updateTTL(d, apiClient); err != nil {
			return err
		}
	}

	if shouldUpdateDriftDetection(d) {
		if err := updateDriftDetection(d, apiClient); err != nil {
			return err
		}
	}

	if d.HasChange("tags") {
		if err := updateTags(d, apiClient); err != nil {
			return err
		}
	}

	if shouldDeploy(d) {
		if d.Get("prevent_auto_deploy").(bool) {
			if diagErr := updateWithoutDeploy(d, apiClient); diagErr != nil {
				return diagErr
			}
		} else {
			if err := deploy(d, apiClient); err != nil {
				return err
			}

			// Unlike create, a failed update must not touch force_destroy: Terraform does not taint on update.
			if d.Get("wait_for_deployment").(bool) {
				return awaitDeployment(ctx, d, apiClient, d.Get("deployment_id").(string), schema.TimeoutUpdate)
			}
		}
	}

	return nil
}

func shouldUpdateTemplate(d *schema.ResourceData) bool {
	return isTemplateless(d) && d.HasChange("without_template_settings.0")
}

func shouldDeploy(d *schema.ResourceData) bool {
	if _, ok := d.GetOk("without_template_settings.0"); ok {
		if d.HasChange("without_template_settings.0.revision") {
			return true
		}
	}

	return d.HasChanges("revision", "configuration", "sub_environment_configuration", "variable_sets", "template_id")
}

func shouldUpdate(d *schema.ResourceData) bool {
	if d.HasChanges("name", "approve_plan_automatically", "deploy_on_push", "run_plan_on_pull_requests", "auto_deploy_by_custom_glob", "auto_deploy_on_path_changes_only", "vcs_commands_alias", "is_remote_backend", "is_inactive", "is_remote_apply_enabled", "vcs_pr_comments_enabled") {
		return true
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("vcs_pr_comments_enabled"); exists {
		// if this field is set to 'false' will return that there is change each time.
		// this is because the terraform SDK is unable to detecred changes between 'unset' and 'false' (sdk limitation).
		if !val.(bool) {
			return true
		}
	}

	return false
}

func shouldUpdateTTL(d *schema.ResourceData) bool {
	return d.HasChange("ttl")
}

func shouldUpdateDriftDetection(d *schema.ResourceData) bool {
	return d.HasChange("drift_detection_cron")
}

func updateTemplate(d *schema.ResourceData, apiClient client.ApiClientInterface) diag.Diagnostics {
	payload, problem := templateCreatePayloadFromParameters("without_template_settings.0", d)
	if problem != nil {
		return problem
	}

	templateId := d.Get("without_template_settings.0.id").(string)

	if _, err := apiClient.TemplateUpdate(templateId, payload); err != nil {
		return diag.Errorf("could not update template: %v", err)
	}

	return nil
}

func updateDriftDetection(d *schema.ResourceData, apiClient client.ApiClientInterface) diag.Diagnostics {
	drift_detection_cron, ok := d.GetOk("drift_detection_cron")
	if !ok || drift_detection_cron.(string) == "" {
		if err := apiClient.EnvironmentStopDriftDetection(d.Id()); err != nil {
			return diag.Errorf("could not stop drift detection: %v", err)
		}
	} else {
		if _, err := apiClient.EnvironmentUpdateDriftDetection(d.Id(), client.EnvironmentSchedulingExpression{
			Enabled: true,
			Cron:    drift_detection_cron.(string),
		}); err != nil {
			return diag.Errorf("could not update drift detection: %v", err)
		}
	}

	return nil
}

// The endpoint applies an RFC 7396 merge-patch, so keys dropped from the configuration must be sent explicitly as null.
func updateTags(d *schema.ResourceData, apiClient client.ApiClientInterface) diag.Diagnostics {
	oldTags, _ := d.GetChange("tags")

	patch := getTagsFromSchema(d)

	for key := range oldTags.(map[string]any) {
		if _, ok := patch[key]; !ok {
			patch[key] = nil
		}
	}

	if _, err := apiClient.EnvironmentUpdateTags(d.Id(), patch); err != nil {
		return diag.Errorf("could not update environment tags: %v", err)
	}

	return nil
}

func getEnvironmentConfigurationScope(d *schema.ResourceData) client.Scope {
	if _, ok := d.GetOk("sub_environment_configuration"); ok {
		return client.ScopeWorkflow
	}

	return client.ScopeEnvironment
}

func getSubEnvironmentConfigurationChanges(d *schema.ResourceData, index int, subEnvironmentId string, apiClient client.ApiClientInterface) (client.ConfigurationChanges, error) {
	configuration := d.Get(fmt.Sprintf("sub_environment_configuration.%d.configuration", index)).([]any)
	configurationChanges := stripIsRequired(getConfigurationVariablesFromSchema(configuration))

	return getUpdateConfigurationVariables(configurationChanges, subEnvironmentId, client.ScopeEnvironment, apiClient)
}

// getSubEnvironmentIdsByAlias resolves each sub environment id from its alias in the latest workflow file.
// The id held in state is positional: it is wrong after a block is inserted, removed or moved.
func getSubEnvironmentIdsByAlias(environmentId string, apiClient client.ApiClientInterface) (map[string]string, error) {
	environment, err := apiClient.Environment(environmentId)
	if err != nil {
		return nil, fmt.Errorf("could not get environment: %w", err)
	}

	idsByAlias := map[string]string{}

	if environment.LatestDeploymentLog.WorkflowFile != nil {
		for alias, subEnvironment := range environment.LatestDeploymentLog.WorkflowFile.Environments {
			// An alias without an environment id is not deployed yet.
			if subEnvironment.EnvironmentId != "" {
				idsByAlias[alias] = subEnvironment.EnvironmentId
			}
		}
	}

	return idsByAlias, nil
}

func deploy(d *schema.ResourceData, apiClient client.ApiClientInterface) diag.Diagnostics {
	deployPayload, err := getDeployPayload(d, apiClient, true)
	if err != nil {
		return diag.FromErr(err)
	}

	// See: https://github.com/env0/terraform-provider-env0/issues/1005
	// If the user requires approval for deployment, we cannot update the template_id.
	if d.HasChange("template_id") {
		environment, err := apiClient.Environment(d.Id())
		if err != nil {
			return diag.Errorf("could not get environment: %v", err)
		}

		if environment.RequiresApproval != nil && *environment.RequiresApproval {
			return diag.Errorf("cannot update template_id when user requires approval for deployment. Please set 'approve_plan_automatically' to 'true' or avoid updating the 'template_id' field")
		}
	}

	subEnvironments, err := getSubEnvironments(d)
	if err != nil {
		return diag.Errorf("failed to extract subenvrionments from resourcedata: %v", err)
	}

	if len(subEnvironments) > 0 {
		deployPayload.SubEnvironments = make(map[string]client.SubEnvironment)

		subEnvironmentIds, err := getSubEnvironmentIdsByAlias(d.Id(), apiClient)
		if err != nil {
			return diag.FromErr(err)
		}

		for i, subEnvironment := range subEnvironments {
			// A sub environment that is not deployed yet has no variables to diff against.
			configurationChanges := subEnvironment.Configuration

			if subEnvironmentId, ok := subEnvironmentIds[subEnvironment.Alias]; ok {
				configurationChanges, err = getSubEnvironmentConfigurationChanges(d, i, subEnvironmentId, apiClient)
				if err != nil {
					return diag.FromErr(err)
				}
			}

			for i := range configurationChanges {
				configurationChanges[i].Scope = client.ScopeEnvironment
			}

			deployPayload.SubEnvironments[subEnvironment.Alias] = client.SubEnvironment{
				Revision:             subEnvironment.Revision,
				Workspace:            subEnvironment.Workspace,
				ConfigurationChanges: configurationChanges,
				UserRequiresApproval: !subEnvironment.ApprovePlanAutomatically,
			}
		}
	}

	deployResponse, err := apiClient.EnvironmentDeploy(d.Id(), deployPayload)
	if err != nil {
		return diag.Errorf("failed deploying environment: %v", err)
	}

	d.Set("deployment_id", deployResponse.Id)

	return nil
}

func updateWithoutDeploy(d *schema.ResourceData, apiClient client.ApiClientInterface) diag.Diagnostics {
	if d.HasChange("configuration") {
		if err := updateEnvironmentConfigurationWithoutDeploy(d, apiClient); err != nil {
			return diag.Errorf("could not update environment configuration variables: %v", err)
		}
	}

	if d.HasChange("sub_environment_configuration") {
		if err := updateSubEnvironmentsConfigurationWithoutDeploy(d, apiClient); err != nil {
			return diag.Errorf("could not update sub environment configuration variables: %v", err)
		}
	}

	if d.HasChange("variable_sets") {
		if err := updateVariableSetsWithoutDeploy(d, apiClient); err != nil {
			return diag.Errorf("could not update variable sets: %v", err)
		}
	}

	return nil
}

// updateEnvironmentConfigurationWithoutDeploy persists the environment's top-level configuration
// variables directly, without a deployment. For a regular environment the scope is ENVIRONMENT; for
// a workflow environment it is WORKFLOW. The WORKFLOW-scoped direct create/update path is unique to
// this prevent_auto_deploy flow (the deploy path ships workflow vars in the deploy payload), but the
// backend supports it: /configuration accepts WORKFLOW-scoped writes and the matching
// workflowEnvironmentId read returns them (verified via an API round-trip on the dev stack).
func updateEnvironmentConfigurationWithoutDeploy(d *schema.ResourceData, apiClient client.ApiClientInterface) error {
	scope := getEnvironmentConfigurationScope(d)

	var configurationChanges client.ConfigurationChanges
	if configuration, ok := d.GetOk("configuration"); ok {
		configurationChanges = stripIsRequired(getConfigurationVariablesFromSchema(configuration.([]any)))
	}

	configurationChanges, err := getUpdateConfigurationVariables(configurationChanges, d.Id(), scope, apiClient)
	if err != nil {
		return err
	}

	return applyConfigurationChangesWithoutDeploy(configurationChanges, scope, d.Id(), apiClient)
}

func updateSubEnvironmentsConfigurationWithoutDeploy(d *schema.ResourceData, apiClient client.ApiClientInterface) error {
	subEnvironments, err := getSubEnvironments(d)
	if err != nil {
		return fmt.Errorf("failed to extract sub environments from resource data: %w", err)
	}

	subEnvironmentIds, err := getSubEnvironmentIdsByAlias(d.Id(), apiClient)
	if err != nil {
		return err
	}

	for i, subEnvironment := range subEnvironments {
		subEnvironmentId, ok := subEnvironmentIds[subEnvironment.Alias]
		if !ok {
			continue
		}

		// Only touch a sub-environment's variables when its own configuration block changed.
		// updateWithoutDeploy is entered on any sub_environment_configuration change (including
		// non-variable fields like workspace/approve_plan_automatically), so without this guard we
		// would recompute deltas and could update/delete variables the user never touched.
		// A changed alias means another block moved to this index, so its variables must be diffed too.
		if !d.HasChange(fmt.Sprintf("sub_environment_configuration.%d.configuration", i)) &&
			!d.HasChange(fmt.Sprintf("sub_environment_configuration.%d.alias", i)) {
			continue
		}

		configurationChanges, err := getSubEnvironmentConfigurationChanges(d, i, subEnvironmentId, apiClient)
		if err != nil {
			return err
		}

		if err := applyConfigurationChangesWithoutDeploy(configurationChanges, client.ScopeEnvironment, subEnvironmentId, apiClient); err != nil {
			return err
		}
	}

	return nil
}

func updateVariableSetsWithoutDeploy(d *schema.ResourceData, apiClient client.ApiClientInterface) error {
	changes, err := getEnvironmentConfigurationSetChanges(d, apiClient)
	if err != nil {
		if errors.Is(err, ErrNoChanges) {
			return nil
		}

		return err
	}

	if len(changes.Assign) > 0 {
		if err := apiClient.AssignConfigurationSets(client.ENVIRONMENT, d.Id(), changes.Assign); err != nil {
			return fmt.Errorf("could not assign variable sets: %w", err)
		}
	}

	if len(changes.Unassign) > 0 {
		if err := apiClient.UnassignConfigurationSets(client.ENVIRONMENT, d.Id(), changes.Unassign); err != nil {
			return fmt.Errorf("could not unassign variable sets: %w", err)
		}
	}

	return nil
}

// applyConfigurationChangesWithoutDeploy persists configuration variable changes one by one
// (create/update/delete) directly to the given scope, without a deployment. Unlike the deploy
// endpoint - which applies all changes atomically - these are sequential per-variable calls, so a
// mid-loop failure leaves the environment partially applied and returns an error; Terraform
// re-reconciles the remaining changes on the next apply. This matches the standalone
// env0_configuration_variable resource's behaviour.
func applyConfigurationChangesWithoutDeploy(configurationChanges client.ConfigurationChanges, scope client.Scope, scopeId string, apiClient client.ApiClientInterface) error {
	for i := range configurationChanges {
		change := configurationChanges[i]

		if change.ToDelete != nil && *change.ToDelete {
			if err := apiClient.ConfigurationVariableDelete(change.Id); err != nil {
				return fmt.Errorf("could not delete configuration variable %q: %w", change.Name, err)
			}

			continue
		}

		params := configurationVariableCreateParams(change, scope, scopeId)

		if change.Id != "" {
			if _, err := apiClient.ConfigurationVariableUpdate(client.ConfigurationVariableUpdateParams{Id: change.Id, CommonParams: params}); err != nil {
				return fmt.Errorf("could not update configuration variable %q: %w", change.Name, err)
			}

			continue
		}

		if _, err := apiClient.ConfigurationVariableCreate(params); err != nil {
			return fmt.Errorf("could not create configuration variable %q: %w", change.Name, err)
		}
	}

	return nil
}

func configurationVariableCreateParams(change client.ConfigurationVariable, scope client.Scope, scopeId string) client.ConfigurationVariableCreateParams {
	params := client.ConfigurationVariableCreateParams{
		Name:        change.Name,
		Value:       change.Value,
		Scope:       scope,
		ScopeId:     scopeId,
		Description: change.Description,
		Regex:       change.Regex,
	}

	if change.Type != nil {
		params.Type = *change.Type
	}

	if change.IsSensitive != nil {
		params.IsSensitive = *change.IsSensitive
	}

	if change.IsReadOnly != nil {
		params.IsReadOnly = *change.IsReadOnly
	}

	if change.IsRequired != nil {
		params.IsRequired = *change.IsRequired
	}

	if change.Schema != nil {
		params.EnumValues = change.Schema.Enum
		params.Format = change.Schema.Format
	}

	return params
}

func update(d *schema.ResourceData, apiClient client.ApiClientInterface) diag.Diagnostics {
	payload, updateEnvPayloadErr := getUpdatePayload(d)

	if updateEnvPayloadErr != nil {
		return diag.Errorf("%v", updateEnvPayloadErr)
	}

	_, err := apiClient.EnvironmentUpdate(d.Id(), payload)
	if err != nil {
		return diag.Errorf("could not update environment: %v", err)
	}

	return nil
}

func updateTTL(d *schema.ResourceData, apiClient client.ApiClientInterface) diag.Diagnostics {
	ttl := d.Get("ttl").(string)
	payload := getTTl(ttl)

	_, err := apiClient.EnvironmentUpdateTTL(d.Id(), payload)
	if err != nil {
		return diag.Errorf("could not update the environment's ttl: %v", err)
	}

	return nil
}

func getEnvironmentVariableSetIdsFromSchema(d *schema.ResourceData) []string {
	var variableSets []string

	if ivariableSets, ok := d.GetOk("variable_sets"); ok {
		for _, ivariableSet := range ivariableSets.([]any) {
			variableSets = append(variableSets, ivariableSet.(string))
		}
	}

	return variableSets
}

func resourceEnvironmentDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	// An environment that is gone is already deleted, whichever call reports it.
	warnGone := func() {
		tflog.Warn(ctx, "Environment not found, removing from state", map[string]any{"id": d.Id()})
	}

	environment, err := apiClient.Environment(d.Id())
	if err != nil {
		if driftDetected(err) {
			warnGone()

			return nil
		}

		return diag.Errorf("could not get environment: %v", err)
	}

	archive := func() diag.Diagnostics {
		if environment.IsArchived != nil && *environment.IsArchived {
			return nil
		}

		if err := apiClient.EnvironmentMarkAsArchived(d.Id()); err != nil {
			if driftDetected(err) {
				warnGone()

				return nil
			}

			return diag.Errorf("could not archive the environment: %v", err)
		}

		return nil
	}

	if d.Get("removal_strategy").(string) == "mark_as_archived" {
		return archive()
	}

	canDestroy := d.Get("force_destroy")

	if canDestroy != true {
		return diag.Errorf(`must enable "force_destroy" safeguard in order to destroy`)
	}

	// Destroying an environment with nothing deployed either fails or queues a redundant
	// destroy run, so archive it instead.
	if environment.Status == environmentStatusInactive || environment.Status == environmentStatusNeverDeployed {
		tflog.Info(ctx, "the environment has nothing deployed, archiving instead of destroying", map[string]any{"id": d.Id(), "status": environment.Status})

		return archive()
	}

	// 'requiresApproval' on the environment is the authoritative request-time signal; it cannot be read
	// from 'approve_plan_automatically' in the state, as the requirement may not come from this resource.
	requiresApproval := environment.RequiresApproval != nil && *environment.RequiresApproval

	var deploymentId string

	// A previous destroy may already be parked waiting for approval. Reuse it instead of queuing a
	// duplicate destroy behind it. Note that a destroy still QUEUED behind another run is not visible in
	// the latest deployment log (it is only written on the transition to IN_PROGRESS), so a rerun in that
	// window still queues a duplicate.
	if environment.LatestDeploymentLog.Type == "destroy" && environment.LatestDeploymentLog.Status == deploymentWaitingForUser {
		deploymentId = environment.LatestDeploymentLog.Id
		// A destroy observed waiting for approval is proof the approval gates it, even when the
		// requirement was decided agent-side and 'requiresApproval' on the environment is not set.
		requiresApproval = true

		tflog.Info(ctx, "reusing the destroy deployment that is already waiting for approval", map[string]any{"deploymentId": deploymentId})
	}

	if deploymentId == "" {
		res, err := apiClient.EnvironmentDestroy(d.Id())
		if err != nil {
			if driftDetected(err) {
				warnGone()

				return nil
			}

			return diag.Errorf("could not delete environment: %v", err)
		}

		// EnvironmentDestroy never returns (nil, nil) in production; this only guards test mocks that
		// stub the call without a return value.
		if res == nil {
			return nil
		}

		deploymentId = res.Id
	}

	// Lazy on purpose: the clean paths below return without building the link, so they never touch
	// ApiEndpoint or OrganizationId.
	approvalHint := approvalHintFor(apiClient, d, deploymentId)

	if d.Get("wait_for_destroy").(bool) {
		if _, err := waitForDeployment(ctx, apiClient, deploymentId, "destroy", d.Timeout(schema.TimeoutDelete), false, approvalHint); err != nil {
			// Only the wait timing out while the deployment is waiting for approval means "approve and
			// rerun". Any other error (a failed status read, an interrupt) is reported as-is.
			var timeoutErr *deploymentTimeoutError
			if errors.As(err, &timeoutErr) && timeoutErr.status == deploymentWaitingForUser {
				return diag.Errorf("destroy deployment '%s' is waiting for approval in env0, approve it %s and run the destroy again", deploymentId, approvalHint())
			}

			return diag.FromErr(err)
		}

		return nil
	}

	// An approval decided agent-side after the plan (an OPA approval policy returning 'pending', or
	// ENV0_REQUIRES_APPROVAL=true from a custom flow) cannot be predicted here, so those destroys stay
	// unverified silently, as they did before the warning existed.
	if !requiresApproval {
		return nil
	}

	detail := fmt.Sprintf("The provider did not wait for the destroy to finish ('wait_for_destroy' is false). The environment requires approval, so the destroy will pause after the plan and only run once it is approved %s. The environment was removed from the Terraform state and is no longer managed by Terraform.", approvalHint())

	return diag.Diagnostics{{
		Severity: diag.Warning,
		Summary:  fmt.Sprintf("destroy deployment '%s' requires approval and was not verified", deploymentId),
		Detail:   detail,
	}}
}

// approvalHintFor renders where to approve a deployment: a direct UI link when the UI host is known, or
// a generic pointer otherwise. It is a closure so callers on a path that never needs the hint do not
// build the link.
func approvalHintFor(apiClient client.ApiClientInterface, d *schema.ResourceData, deploymentId string) func() string {
	return func() string {
		if url := deploymentUrl(apiClient, d.Get("project_id").(string), d.Id(), deploymentId); url != "" {
			return "at " + url
		}

		return "in the env0 UI"
	}
}

// A deployment parked on user approval returns a warning rather than holding the apply open for a
// click in the env0 UI.
func awaitDeployment(ctx context.Context, d *schema.ResourceData, apiClient client.ApiClientInterface, deploymentId string, timeoutKey string) diag.Diagnostics {
	name := d.Get("name").(string)

	approvalHint := approvalHintFor(apiClient, d, deploymentId)

	status, err := waitForDeployment(ctx, apiClient, deploymentId, "deploy", d.Timeout(timeoutKey), true, approvalHint)
	if err != nil {
		return diag.Errorf("deployment '%s' of environment '%s' did not succeed: %v", deploymentId, name, err)
	}

	if status == deploymentWaitingForUser {
		return diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "env0 deployment is waiting for approval",
			Detail:   fmt.Sprintf("Deployment '%s' of environment '%s' is waiting for approval %s. Terraform did not wait for it; 'output' will refresh once it is applied.", deploymentId, name, approvalHint()),
		}}
	}

	environment, err := apiClient.Environment(d.Id())
	if err != nil {
		return diag.Errorf("could not get environment after deployment '%s' finished: %v", deploymentId, err)
	}

	d.Set("deployment_id", environment.LatestDeploymentLogId)
	setEnvironmentOutput(d, environment)

	// env0 can start another run (a queued push build, drift detection) the moment this one finishes.
	// Read takes both attributes from whatever is latest, so pinning them to the awaited deployment here
	// would not survive the next refresh - report the divergence instead of presenting another run's
	// output as this apply's result.
	if environment.LatestDeploymentLogId != deploymentId {
		return diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "env0 started another deployment while Terraform was waiting",
			Detail:   fmt.Sprintf("Deployment '%s' of environment '%s' succeeded, but '%s' has since become the environment's latest deployment. 'deployment_id' and 'output' describe that one.", deploymentId, name, environment.LatestDeploymentLogId),
		}}
	}

	return nil
}

// deploymentTimeoutError marks the wait timing out, so callers can tell "the deployment is still waiting"
// apart from a failed status read or a cancelled context.
type deploymentTimeoutError struct {
	deploymentType string
	status         string
}

func (e *deploymentTimeoutError) Error() string {
	return fmt.Sprintf("timeout! last '%s' deployment status was '%s'", e.deploymentType, e.status)
}

// waitForDeployment polls a deployment until it reaches a terminal status, the timeout elapses or ctx is
// cancelled. It returns the last observed deployment status. When returnOnApproval is true a deployment
// in WAITING_FOR_USER returns immediately; otherwise the wait keeps pending, so an approval in env0
// completes it. approvalHint is resolved lazily on the first WAITING_FOR_USER and logged, so the user
// gets the approval link as soon as the deployment starts waiting rather than only when the wait times
// out, and a wait that never hits the approval gate never builds the link.
func waitForDeployment(ctx context.Context, apiClient client.ApiClientInterface, deploymentId string, deploymentType string, timeout time.Duration, returnOnApproval bool, approvalHint func() string) (string, error) {
	waitInterval := time.Second * 10

	if os.Getenv("TF_ACC") == "1" { // For acceptance tests reducing interval to 1 second and clamping timeout to 10 seconds.
		waitInterval = time.Second
		timeout = min(timeout, time.Second*10)
	}

	ticker := time.NewTicker(waitInterval) // When invoked - check the status.
	defer ticker.Stop()

	timer := time.NewTimer(timeout) // When invoked - timeout.
	defer timer.Stop()

	var status string

	loggedApprovalHint := false

	for {
		deployment, err := apiClient.EnvironmentDeploymentLog(deploymentId)
		if err != nil {
			return status, fmt.Errorf("failed to get environment deployment '%s': %w", deploymentId, err)
		}

		status = deployment.Status

		if slices.Contains([]string{"TIMEOUT", "FAILURE", "CANCELLED", "INTERNAL_FAILURE", "ABORTING", "ABORTED", "SKIPPED", "NEVER_DEPLOYED"}, status) {
			return status, fmt.Errorf("failed to wait for environment %s to complete, deployment status is: %s", deploymentType, status)
		}

		if status == "SUCCESS" {
			return status, nil
		}

		tflog.Info(ctx, "current deployment status", map[string]any{"deploymentId": deploymentId, "deploymentType": deploymentType, "status": status})

		if status == deploymentWaitingForUser {
			if returnOnApproval {
				return status, nil
			}

			if !loggedApprovalHint {
				tflog.Warn(ctx, fmt.Sprintf("deployment is waiting for approval in env0, approve it %s to proceed", approvalHint()), map[string]any{"deploymentId": deploymentId, "deploymentType": deploymentType})

				loggedApprovalHint = true
			} else {
				tflog.Warn(ctx, "deployment is still waiting for approval in env0", map[string]any{"deploymentId": deploymentId, "deploymentType": deploymentType})
			}
		}

		select {
		case <-timer.C:
			return status, &deploymentTimeoutError{deploymentType: deploymentType, status: status}
		case <-ctx.Done():
			// The SDK applies the resource timeout as a context deadline, so it usually fires before the timer.
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return status, &deploymentTimeoutError{deploymentType: deploymentType, status: status}
			}

			return status, ctx.Err()
		case <-ticker.C:
		}
	}
}

func getCreatePayload(d *schema.ResourceData, apiClient client.ApiClientInterface, templateType string) (client.EnvironmentCreate, diag.Diagnostics) {
	var payload client.EnvironmentCreate

	if err := readResourceData(&payload, d); err != nil {
		return client.EnvironmentCreate{}, diag.Errorf("schema resource data deserialization failed: %v", err)
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("vcs_pr_comments_enabled"); exists {
		payload.VcsPrCommentsEnabled = new(val.(bool))
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("deploy_on_push"); exists {
		payload.ContinuousDeployment = new(val.(bool))
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("run_plan_on_pull_requests"); exists {
		payload.PullRequestPlanDeployments = new(val.(bool))
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("prevent_auto_deploy"); exists {
		payload.PreventAutoDeploy = new(val.(bool))
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("auto_deploy_on_path_changes_only"); exists {
		payload.AutoDeployOnPathChangesOnly = new(val.(bool))
	}

	isWorkflow := templateType == client.WORKFLOW

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("approve_plan_automatically"); exists {
		payload.RequiresApproval = new(!val.(bool))

		if isWorkflow && *payload.RequiresApproval {
			return client.EnvironmentCreate{}, diag.Errorf("approve_plan_automatically cannot be 'false' for workflows")
		}
	}

	// For 'Workflows', the 'root' environment should never require an approval.
	if isWorkflow {
		payload.RequiresApproval = new(false)
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("is_remote_backend"); exists {
		payload.IsRemoteBackend = new(val.(bool))
	}

	if err := assertEnvironment(d); err != nil {
		return client.EnvironmentCreate{}, err
	}

	if configuration, ok := d.GetOk("configuration"); ok {
		configurationChanges := stripIsRequired(getConfigurationVariablesFromSchema(configuration.([]any)))
		payload.ConfigurationChanges = &configurationChanges
	}

	if ttl, ok := d.GetOk("ttl"); ok {
		ttlPayload := getTTl(ttl.(string))
		payload.TTL = &ttlPayload
	}

	if tags := getTagsFromSchema(d); len(tags) > 0 {
		payload.Tags = tags
	}

	if drift_detection_cron, ok := d.GetOk("drift_detection_cron"); ok && drift_detection_cron.(string) != "" {
		payload.DriftDetectionRequest = &client.DriftDetectionRequest{
			Enabled: true,
			Cron:    drift_detection_cron.(string),
		}
	}

	variableSets := getEnvironmentVariableSetIdsFromSchema(d)
	if len(variableSets) > 0 {
		payload.ConfigurationSetChanges = &client.ConfigurationSetChanges{
			Assign: variableSets,
		}
	}

	deployPayload, err := getDeployPayload(d, apiClient, false)
	if err != nil {
		return client.EnvironmentCreate{}, diag.FromErr(err)
	}

	subEnvironments, err := getSubEnvironments(d)
	if err != nil {
		return client.EnvironmentCreate{}, diag.Errorf("failed to extract subenvrionments from resourcedata: %v", err)
	}

	if len(subEnvironments) > 0 {
		payload.Type = "workflow"

		deployPayload.SubEnvironments = make(map[string]client.SubEnvironment)

		for _, subEnvironment := range subEnvironments {
			deployPayload.SubEnvironments[subEnvironment.Alias] = client.SubEnvironment{
				Revision:             subEnvironment.Revision,
				ConfigurationChanges: subEnvironment.Configuration,
				Workspace:            subEnvironment.Workspace,
				UserRequiresApproval: !subEnvironment.ApprovePlanAutomatically,
			}
		}
	}

	// Send an empty vcs_commands_alias if vcs_pr_comments_enabled is 'false' or unset - https://github.com/env0/terraform-provider-env0/issues/964
	if payload.VcsPrCommentsEnabled == nil || !*payload.VcsPrCommentsEnabled {
		payload.VcsCommandsAlias = ""
	}

	payload.DeployRequest = &deployPayload

	return payload, nil
}

func assertEnvironment(d *schema.ResourceData) diag.Diagnostics {
	continuousDeployment := d.Get("deploy_on_push").(bool)
	pullRequestPlanDeployments := d.Get("run_plan_on_pull_requests").(bool)
	autoDeployOnPathChangesOnly := d.Get("auto_deploy_on_path_changes_only").(bool)
	autoDeployByCustomGlob := d.Get("auto_deploy_by_custom_glob").(string)

	if autoDeployByCustomGlob != "" {
		if !continuousDeployment && !pullRequestPlanDeployments {
			return diag.Errorf("run_plan_on_pull_requests or deploy_on_push must be enabled for auto_deploy_by_custom_glob")
		}

		if !autoDeployOnPathChangesOnly {
			return diag.Errorf("cannot set auto_deploy_by_custom_glob when auto_deploy_on_path_changes_only is disabled")
		}
	}

	isRemoteApplyEnabled := d.Get("is_remote_apply_enabled").(bool)
	isRemotedBackend := d.Get("is_remote_backend").(bool)
	approvePlanAutomatically := d.Get("approve_plan_automatically").(bool)

	if isRemoteApplyEnabled && (!isRemotedBackend || !approvePlanAutomatically) {
		return diag.Errorf("cannot set is_remote_apply_enabled when approve_plan_automatically or is_remote_backend are disabled")
	}

	return nil
}

func getUpdatePayload(d *schema.ResourceData) (client.EnvironmentUpdate, diag.Diagnostics) {
	var payload client.EnvironmentUpdate

	if err := readResourceData(&payload, d); err != nil {
		return client.EnvironmentUpdate{}, diag.Errorf("schema resource data deserialization failed: %v", err)
	}

	// Because the terraform SDK is unable to detecred changes between 'unset' and 'false' (sdk limitation): always set a value here (even if there's no change).
	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("vcs_pr_comments_enabled"); exists {
		payload.VcsPrCommentsEnabled = new(val.(bool))
	}

	if d.HasChange("approve_plan_automatically") {
		payload.RequiresApproval = new(!d.Get("approve_plan_automatically").(bool))
	}

	if d.HasChange("deploy_on_push") {
		payload.ContinuousDeployment = new(d.Get("deploy_on_push").(bool))
	}

	if d.HasChange("run_plan_on_pull_requests") {
		payload.PullRequestPlanDeployments = new(d.Get("run_plan_on_pull_requests").(bool))
	}

	if d.HasChange("auto_deploy_on_path_changes_only") {
		payload.AutoDeployOnPathChangesOnly = new(d.Get("auto_deploy_on_path_changes_only").(bool))
	}

	if d.HasChange("is_remote_backend") {
		payload.IsRemoteBackend = new(d.Get("is_remote_backend").(bool))
	}

	if d.HasChange("is_inactive") {
		payload.IsArchived = new(d.Get("is_inactive").(bool))
	}

	// Send an empty vcs_commands_alias if vcs_pr_comments_enabled is 'false' or unset - https://github.com/env0/terraform-provider-env0/issues/964
	if payload.VcsPrCommentsEnabled == nil || !*payload.VcsPrCommentsEnabled {
		payload.VcsCommandsAlias = ""
	}

	if err := assertEnvironment(d); err != nil {
		return client.EnvironmentUpdate{}, err
	}

	return payload, nil
}

func getEnvironmentConfigurationSetChanges(d *schema.ResourceData, apiClient client.ApiClientInterface) (*client.ConfigurationSetChanges, error) {
	variableSetsFromSchema := getEnvironmentVariableSetIdsFromSchema(d)

	variableSetFromApi, err := getEnvironmentVariableSetIdsFromApi(d, apiClient)
	if err != nil {
		return nil, err
	}

	var assignVariableSets []string

	var unassignVariableSets []string

	for _, sv := range variableSetsFromSchema {
		found := slices.Contains(variableSetFromApi, sv)

		if !found {
			assignVariableSets = append(assignVariableSets, sv)
		}
	}

	for _, av := range variableSetFromApi {
		found := slices.Contains(variableSetsFromSchema, av)

		if !found {
			unassignVariableSets = append(unassignVariableSets, av)
		}
	}

	if assignVariableSets == nil && unassignVariableSets == nil {
		return nil, ErrNoChanges
	}

	return &client.ConfigurationSetChanges{
		Assign:   assignVariableSets,
		Unassign: unassignVariableSets,
	}, nil
}

func getDeployPayload(d *schema.ResourceData, apiClient client.ApiClientInterface, isRedeploy bool) (client.DeployRequest, error) {
	payload := client.DeployRequest{}

	var err error

	if isTemplateless(d) {
		if templateId, ok := d.GetOk("without_template_settings.0.id"); ok {
			payload.BlueprintId = templateId.(string)
		}
	} else {
		payload.BlueprintId = d.Get("template_id").(string)
	}

	if revision, ok := d.GetOk("revision"); ok {
		payload.BlueprintRevision = revision.(string)
	}

	// For 'Workflows', the 'root' environment should never require a user approval.
	if _, ok := d.GetOk("sub_environment_configuration"); ok {
		payload.UserRequiresApproval = new(false)
	}

	if isRedeploy {
		if revision, ok := d.GetOk("without_template_settings.0.revision"); ok {
			payload.BlueprintRevision = revision.(string)
		}

		if configuration, ok := d.GetOk("configuration"); ok && isRedeploy {
			configurationChanges := stripIsRequired(getConfigurationVariablesFromSchema(configuration.([]any)))
			scope := getEnvironmentConfigurationScope(d)

			configurationChanges, err = getUpdateConfigurationVariables(configurationChanges, d.Get("id").(string), scope, apiClient)
			if err != nil {
				return client.DeployRequest{}, err
			}

			payload.ConfigurationChanges = &configurationChanges
		}

		if _, managed := d.GetOk("variable_sets"); managed || d.HasChange("variable_sets") {
			payload.ConfigurationSetChanges, err = getEnvironmentConfigurationSetChanges(d, apiClient)
			if err != nil && !errors.Is(err, ErrNoChanges) {
				return client.DeployRequest{}, err
			}
		}
	}

	//nolint:staticcheck // https://github.com/hashicorp/terraform-plugin-sdk/issues/817
	if val, exists := d.GetOkExists("approve_plan_automatically"); exists {
		payload.UserRequiresApproval = new(!val.(bool))
	}

	return payload, nil
}

func getTTl(date string) client.TTL {
	if date != "" {
		return client.TTL{
			Type:  client.TTLTypeDate,
			Value: date,
		}
	}

	return client.TTL{
		Type:  client.TTlTypeInfinite,
		Value: "",
	}
}

func getUpdateConfigurationVariables(configurationChanges client.ConfigurationChanges, environmentId string, scope client.Scope, apiClient client.ApiClientInterface) (client.ConfigurationChanges, error) {
	existVariables, err := apiClient.ConfigurationVariablesByScope(scope, environmentId)
	if err != nil {
		return client.ConfigurationChanges{}, fmt.Errorf("could not get environment configuration variables: %w", err)
	}

	configurationChanges = linkToExistConfigurationVariables(configurationChanges, existVariables)
	configurationChanges = deleteUnusedConfigurationVariables(configurationChanges, existVariables)

	return configurationChanges, nil
}

func deleteUnusedConfigurationVariables(configurationChanges client.ConfigurationChanges, existVariables client.ConfigurationChanges) client.ConfigurationChanges {
	for _, existVariable := range existVariables {
		if isExist, _ := isVariableExist(configurationChanges, existVariable); !isExist {
			toDelete := true
			existVariable.ToDelete = &toDelete
			configurationChanges = append(configurationChanges, existVariable)
		}
	}

	return configurationChanges
}

func linkToExistConfigurationVariables(configurationChanges client.ConfigurationChanges, existVariables client.ConfigurationChanges) client.ConfigurationChanges {
	updateConfigurationChanges := client.ConfigurationChanges{}

	for _, change := range configurationChanges {
		if isExist, existVariable := isVariableExist(existVariables, change); isExist {
			change.Id = existVariable.Id
		}

		updateConfigurationChanges = append(updateConfigurationChanges, change)
	}

	return updateConfigurationChanges
}

func isVariableExist(variables client.ConfigurationChanges, search client.ConfigurationVariable) (bool, client.ConfigurationVariable) {
	for _, variable := range variables {
		if variable.Name == search.Name && typeEqual(variable, search) {
			return true, variable
		}
	}

	return false, client.ConfigurationVariable{}
}

// A nil type means environment.
func typeEqual(variable client.ConfigurationVariable, search client.ConfigurationVariable) bool {
	return typeOrDefault(variable.Type) == typeOrDefault(search.Type)
}

func typeOrDefault(variableType *client.ConfigurationVariableType) client.ConfigurationVariableType {
	if variableType == nil {
		return client.ConfigurationVariableTypeEnvironment
	}

	return *variableType
}

// State holds the type as "environment" or "terraform". A missing type means environment.
func matchesStateVariable(remote client.ConfigurationVariable, variable map[string]any) bool {
	variableName, _ := variable["name"].(string)
	variableType, _ := variable["type"].(string)
	stateType, _ := client.GetConfigurationVariableType(variableType)

	return remote.Name == variableName && typeOrDefault(remote.Type) == stateType
}

func getEnvironmentByName(meta any, name string, projectId string, excludeArchived bool) (client.Environment, diag.Diagnostics) {
	apiClient := meta.(client.ApiClientInterface)

	environmentsByName, err := apiClient.EnvironmentsByName(name)
	if err != nil {
		return client.Environment{}, diag.Errorf("Could not get Environment: %v", err)
	}

	filteredEnvironments := []client.Environment{}

	for _, candidate := range environmentsByName {
		if excludeArchived && candidate.IsArchived != nil && *candidate.IsArchived {
			continue
		}

		if projectId != "" && candidate.ProjectId != projectId {
			continue
		}

		filteredEnvironments = append(filteredEnvironments, candidate)
	}

	if len(filteredEnvironments) > 1 {
		return client.Environment{}, diag.Errorf("Found multiple environments for name: %s. Use ID instead or make sure environment names are unique %v", name, environmentsByName)
	}

	if len(filteredEnvironments) == 0 {
		return client.Environment{}, diag.Errorf("Could not find an env0 environment with name %s", name)
	}

	return filteredEnvironments[0], nil
}

func getEnvironmentById(environmentId string, meta any) (client.Environment, diag.Diagnostics) {
	apiClient := meta.(client.ApiClientInterface)

	environment, err := apiClient.Environment(environmentId)
	if err != nil {
		return client.Environment{}, diag.Errorf("Could not find environment: %v", err)
	}

	return environment, nil
}

func resourceEnvironmentImport(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	id := d.Id()

	var getErr diag.Diagnostics

	var environment client.Environment

	_, err := uuid.Parse(id)
	if err == nil {
		tflog.Info(ctx, "Resolving environment by id", map[string]any{"id": id})
		environment, getErr = getEnvironmentById(id, meta)
	} else {
		tflog.Info(ctx, "Resolving environment by name", map[string]any{"name": id})

		environment, getErr = getEnvironmentByName(meta, id, "", false)
	}

	if getErr != nil {
		return nil, errors.New(getErr[0].Summary)
	}

	apiClient := meta.(client.ApiClientInterface)

	d.SetId(environment.Id)

	scope := client.ScopeEnvironment
	if environment.LatestDeploymentLog.WorkflowFile != nil && len(environment.LatestDeploymentLog.WorkflowFile.Environments) > 0 {
		scope = client.ScopeWorkflow
	}

	environmentConfigurationVariables, err := getManagedEnvironmentConfigurationFromApi(d, apiClient, scope, environment.Id)
	if err != nil {
		return nil, fmt.Errorf("could not get environment configuration variables: %w", err)
	}

	environmentVariableSetIds, err := getManagedEnvironmentVariableSetIdsFromApi(d, apiClient)
	if err != nil {
		return nil, fmt.Errorf("could not get environment variable sets: %w", err)
	}

	d.Set("deployment_id", environment.LatestDeploymentLogId)

	if environment.IsSingleUseBlueprint {
		templateId := environment.BlueprintId
		if templateId == "" {
			templateId = environment.LatestDeploymentLog.BlueprintId
		}

		template, err := apiClient.Template(templateId)
		if err != nil {
			return nil, fmt.Errorf("failed to get template with id %s: %w", templateId, err)
		}

		if err := templateRead("without_template_settings", template, d); err != nil {
			return nil, fmt.Errorf("failed to write template to schema: %w", err)
		}
	}

	if err := setEnvironmentSchema(ctx, d, environment, environmentConfigurationVariables, environmentVariableSetIds); err != nil {
		return nil, err
	}

	if environment.IsRemoteBackend != nil {
		d.Set("is_remote_backend", *environment.IsRemoteBackend)
	}

	if environment.AutoDeployOnPathChangesOnly != nil {
		d.Set("auto_deploy_on_path_changes_only", *environment.AutoDeployOnPathChangesOnly)
	}

	d.Set("force_destroy", false)
	d.Set("wait_for_destroy", false)
	d.Set("wait_for_deployment", false)
	d.Set("removal_strategy", "destroy")

	d.Set("vcs_pr_comments_enabled", environment.VcsCommandsAlias != "" || environment.VcsPrCommentsEnabled)

	return []*schema.ResourceData{d}, nil
}
