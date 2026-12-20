package env0

import (
	"context"
	"errors"
	"fmt"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const azureDevOpsVcsType = "AzureDevOps"

var azureDevOpsManagedIdentityFields = []string{"tenant_id", "client_id", "organization_name"}

var errAzureDevOpsOAuthConnection = errors.New("this resource manages only Azure DevOps managed identity connections: reference an OAuth connection with the env0_vcs_connection data source")

func resourceVcsConnection() *schema.Resource {
	return &schema.Resource{
		Description: "Creates a VCS connection: a self-hosted VCS server (BitBucketServer, GitLabEnterprise, GitHubEnterprise), or Azure DevOps with an Azure managed identity. " +
			"To use Azure DevOps with OAuth, authorize the connection in the env0 UI and reference it with the `env0_vcs_connection` data source.",

		CreateContext: resourceVcsConnectionCreate,
		ReadContext:   resourceVcsConnectionRead,
		UpdateContext: resourceVcsConnectionUpdate,
		DeleteContext: resourceVcsConnectionDelete,
		CustomizeDiff: customizeVcsConnectionDiff,

		Importer: &schema.ResourceImporter{StateContext: resourceVcsConnectionImport},

		Schema: map[string]*schema.Schema{
			"type": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "the VCS type (BitBucketServer, GitLabEnterprise, GitHubEnterprise, or AzureDevOps)",
				ValidateDiagFunc: NewStringInValidator([]string{
					"BitBucketServer",
					"GitLabEnterprise",
					"GitHubEnterprise",
					azureDevOpsVcsType,
				}),
			},
			"name": {
				Type:     schema.TypeString,
				Optional: true,
				Description: "name of the VCS connection. Required for self-hosted types, optional for AzureDevOps. " +
					"Renaming an AzureDevOps connection replaces it, which fails while templates or environments use the connection",
			},
			"url": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "URL of the VCS server. This can either be a 'VCS URL' (e.g.: https://github.com) or 'Repository URL' (E.g.: https://github.com/env0/myrepo). Required for self-hosted types, not used by AzureDevOps",
				ValidateDiagFunc: ValidateUrl,
			},
			"vcs_agent_key": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "VCS agent key. Use a custom agent key or 'ENV0_DEFAULT' to use the default env0 agent. Not used by AzureDevOps",
			},
			"tenant_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Description:   "AzureDevOps only (required): the Microsoft Entra tenant ID of the managed identity",
				RequiredWith:  azureDevOpsManagedIdentityFields,
				ConflictsWith: []string{"url", "vcs_agent_key"},
			},
			"client_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Description:   "AzureDevOps only (required): the client ID of the managed identity",
				RequiredWith:  azureDevOpsManagedIdentityFields,
				ConflictsWith: []string{"url", "vcs_agent_key"},
			},
			"organization_name": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Description:   "AzureDevOps only (required): the Azure DevOps organization the managed identity can access",
				RequiredWith:  azureDevOpsManagedIdentityFields,
				ConflictsWith: []string{"url", "vcs_agent_key"},
			},
		},
	}
}

func customizeVcsConnectionDiff(ctx context.Context, d *schema.ResourceDiff, meta any) error {
	vcsType := d.Get("type").(string)

	requiredFields := []string{"name", "url"}
	if vcsType == azureDevOpsVcsType {
		requiredFields = azureDevOpsManagedIdentityFields
	}

	for _, field := range requiredFields {
		if d.NewValueKnown(field) && d.Get(field).(string) == "" {
			return fmt.Errorf("%s is required for type %s", field, vcsType)
		}
	}

	// The API takes no changes to an Azure DevOps connection.
	if vcsType == azureDevOpsVcsType && d.Id() != "" && d.HasChange("name") {
		return d.ForceNew("name")
	}

	return nil
}

func resourceVcsConnectionCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	var payload client.VcsConnectionCreatePayload
	if err := readResourceData(&payload, d); err != nil {
		return diag.Errorf("schema resource data deserialization failed: %v", err)
	}

	if payload.Type == azureDevOpsVcsType {
		var identity client.AzureDevOpsManagedIdentity
		if err := readResourceData(&identity, d); err != nil {
			return diag.Errorf("schema resource data deserialization failed: %v", err)
		}

		// A token left by a failed connection create is reused on retry, since the API keeps one token per identity.
		token, err := apiClient.AzureDevOpsManagedIdentityTokenCreate(identity)
		if err != nil {
			return diag.Errorf("could not create the Azure DevOps managed identity token: %v", err)
		}

		payload.TokenId = token.Id
	}

	vcsConnection, err := apiClient.VcsConnectionCreate(payload)
	if err != nil {
		return diag.Errorf("could not create VCS connection: %v", err)
	}

	d.SetId(vcsConnection.Id)

	return nil
}

func resourceVcsConnectionRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	vcsConnection, err := apiClient.VcsConnection(d.Id())
	if err != nil {
		return diag.Errorf("could not get VCS connection: %v", err)
	}

	if err := writeResourceData(vcsConnection, d); err != nil {
		return diag.Errorf("schema resource data serialization failed: %v", err)
	}

	if vcsConnection.Type != azureDevOpsVcsType {
		return nil
	}

	identity, err := getAzureDevOpsManagedIdentity(apiClient, vcsConnection)
	if errors.Is(err, errAzureDevOpsOAuthConnection) {
		return nil
	}

	if err != nil {
		return diag.FromErr(err)
	}

	if err := writeResourceData(identity, d); err != nil {
		return diag.Errorf("schema resource data serialization failed: %v", err)
	}

	return nil
}

func getAzureDevOpsManagedIdentity(apiClient client.ApiClientInterface, vcsConnection *client.VcsConnection) (*client.AzureDevOpsManagedIdentity, error) {
	if vcsConnection.TokenId == "" {
		return nil, errAzureDevOpsOAuthConnection
	}

	token, err := apiClient.GitToken(vcsConnection.TokenId)
	if err != nil {
		return nil, fmt.Errorf("could not get the Azure DevOps token of the VCS connection: %w", err)
	}

	if token.AzureDevOpsManagedIdentity == nil {
		return nil, errAzureDevOpsOAuthConnection
	}

	return token.AzureDevOpsManagedIdentity, nil
}

func resourceVcsConnectionUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	var payload client.VcsConnectionUpdatePayload
	if err := readResourceData(&payload, d); err != nil {
		return diag.Errorf("schema resource data deserialization failed: %v", err)
	}

	if _, err := apiClient.VcsConnectionUpdate(d.Id(), payload); err != nil {
		return diag.Errorf("could not update VCS connection: %v", err)
	}

	return resourceVcsConnectionRead(ctx, d, meta)
}

func resourceVcsConnectionDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	if err := apiClient.VcsConnectionDelete(d.Id()); err != nil {
		return diag.Errorf("could not delete VCS connection: %v", err)
	}

	return nil
}

func getVcsConnectionByName(name string, meta any) (*client.VcsConnection, error) {
	apiClient := meta.(client.ApiClientInterface)

	vcsConnections, err := apiClient.VcsConnections()
	if err != nil {
		return nil, err
	}

	var foundConnections []client.VcsConnection

	for _, connection := range vcsConnections {
		if connection.Name == name {
			foundConnections = append(foundConnections, connection)
		}
	}

	if len(foundConnections) == 0 {
		return nil, fmt.Errorf("VCS connection with name %v not found", name)
	}

	if len(foundConnections) > 1 {
		return nil, fmt.Errorf("found multiple VCS connections with name: %s. Use id instead or make sure VCS connection names are unique %v", name, foundConnections)
	}

	return &foundConnections[0], nil
}

func getVcsConnection(ctx context.Context, id string, meta any) (*client.VcsConnection, error) {
	if _, err := uuid.Parse(id); err == nil {
		tflog.Info(ctx, "Resolving VCS connection by id", map[string]any{"id": id})

		return meta.(client.ApiClientInterface).VcsConnection(id)
	}

	tflog.Info(ctx, "Resolving VCS connection by name", map[string]any{"name": id})

	return getVcsConnectionByName(id, meta)
}

func resourceVcsConnectionImport(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	vcsConnection, err := getVcsConnection(ctx, d.Id(), meta)
	if err != nil {
		return nil, err
	}

	if vcsConnection.Type == azureDevOpsVcsType {
		if _, err := getAzureDevOpsManagedIdentity(meta.(client.ApiClientInterface), vcsConnection); err != nil {
			return nil, fmt.Errorf("could not import VCS connection %s: %w", vcsConnection.Id, err)
		}
	}

	if err := writeResourceData(vcsConnection, d); err != nil {
		return nil, fmt.Errorf("schema resource data serialization failed: %w", err)
	}

	return []*schema.ResourceData{d}, nil
}
