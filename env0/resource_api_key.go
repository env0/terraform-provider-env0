package env0

import (
	"context"
	"errors"
	"fmt"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/env0/terraform-provider-env0/client/http"
	"github.com/google/uuid"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	organizationRoleAdmin = "Admin"
	organizationRoleUser  = "User"
)

func resourceApiKey() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceApiKeyCreate,
		ReadContext:   resourceApiKeyRead,
		UpdateContext: resourceApiKeyUpdate,
		DeleteContext: resourceApiKeyDelete,

		Importer: &schema.ResourceImporter{StateContext: resourceApiKeyImport},

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Description: "the api key name",
				Required:    true,
				ForceNew:    true,
			},
			"organization_role": {
				Type:        schema.TypeString,
				Description: "the api key type. 'Admin', 'User' or a custom role id. Defaults to 'Admin'. For more details check https://docs.env0.com/docs/api-keys",
				Default:     organizationRoleAdmin,
				Optional:    true,
				ForceNew:    true,
				ValidateDiagFunc: func(i any, p cty.Path) diag.Diagnostics {
					val := i.(string)
					if val != organizationRoleAdmin && val != organizationRoleUser {
						_, err := uuid.Parse(val)
						if err != nil {
							return diag.Errorf("Organization role must be either 'Admin', 'User' or a custom role id, got: %s", val)
						}
					}

					return nil
				},
			},
			"project_permissions": {
				Type:        schema.TypeSet,
				Optional:    true,
				ForceNew:    true,
				Description: "Project-specific permissions. Only valid when organization_role is 'User' or a custom role id",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"project_id": {
							Type:        schema.TypeString,
							Required:    true,
							ForceNew:    true,
							Description: "The project ID to assign permissions to",
						},
						"project_role": {
							Type:             schema.TypeString,
							Required:         true,
							ForceNew:         true,
							Description:      "The role for this project. Must be one of: Planner, Viewer, Deployer, Admin",
							ValidateDiagFunc: NewStringInValidator([]string{"Planner", "Viewer", "Deployer", "Admin"}),
						},
					},
				},
			},
			"omit_api_key_secret": {
				Type:        schema.TypeBool,
				Description: "if set to 'true' will omit the api_key_secret from the state. This would mean that the api_key_secret cannot be used",
				Optional:    true,
				ForceNew:    true,
				// An imported key has no secret in the state, so there is nothing to omit and setting 'true' must not
				// replace the key. A new key (no id yet) or a key that holds a secret keeps the replacement.
				DiffSuppressFunc: func(_, _, newValue string, d *schema.ResourceData) bool {
					return d.Id() != "" && newValue == "true" && d.Get("api_key_secret").(string) == ""
				},
			},
			"api_key_secret": {
				Type:        schema.TypeString,
				Description: "the api key secret. This attribute is not computed for imported resources. Note that this will be written to the state file. To omit the secret: set 'omit_api_key_secret' to 'true'",
				Computed:    true,
				Sensitive:   true,
			},
			"api_key_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "the api key id",
			},
			"ip_allowlist": {
				Type:        schema.TypeSet,
				Optional:    true,
				MaxItems:    50,
				Description: "the IP addresses this api key may be used from: an address ('198.51.100.7'), a CIDR subnet ('198.51.100.0/28') or a range ('198.51.100.40-198.51.100.60'), IPv4 or IPv6. Applies on top of the organization's IP allowlist, so an empty or omitted list only removes the per-key restriction. A change can take up to an hour to apply on the API. Terraform owns the list: one set in the env0 UI shows as drift and the next apply clears it",
				Elem: &schema.Schema{
					Type:             schema.TypeString,
					ValidateDiagFunc: validateIpAllowlistEntry,
				},
			},
		},
	}
}

func writeApiKeyResourceData(apiKey *client.ApiKey, d *schema.ResourceData) error {
	if err := writeResourceData(apiKey, d); err != nil {
		return err
	}

	return d.Set("ip_allowlist", fromIpAllowlistRules(apiKey.IpAllowlist))
}

func resourceApiKeyCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	organizationRole := d.Get("organization_role").(string)
	if organizationRole == organizationRoleAdmin && len(d.Get("project_permissions").(*schema.Set).List()) > 0 {
		return diag.Errorf("project_permissions cannot be set when organization_role is Admin")
	}

	var payload client.ApiKeyCreatePayload

	payload.Name = d.Get("name").(string)

	if err := readResourceData(&payload.Permissions, d); err != nil {
		return diag.Errorf("schema resource data deserialization failed: %v", err)
	}

	apiKey, err := apiClient.ApiKeyCreate(payload)
	if err != nil {
		return diag.Errorf("could not create api key: %v", err)
	}

	var ipAllowlist []client.IpAllowlistRule

	if entries := d.Get("ip_allowlist").(*schema.Set).List(); len(entries) > 0 {
		withAllowlist, err := apiClient.ApiKeyUpdateIpAllowlist(apiKey.Id, toIpAllowlistRules(entries))
		if err != nil {
			// The key was never restricted, so it must not be left behind.
			if deleteErr := apiClient.ApiKeyDelete(apiKey.Id); deleteErr != nil {
				return diag.Errorf("could not set the api key ip_allowlist: %v. Deleting the new api key %s also failed, delete it by hand: %v", err, apiKey.Id, deleteErr)
			}

			return diag.Errorf("could not set the api key ip_allowlist: %v", err)
		}

		ipAllowlist = withAllowlist.IpAllowlist
	}

	if err := writeResourceData(apiKey, d); err != nil {
		return diag.Errorf("schema resource data serialization failed: %v", err)
	}

	if err := d.Set("ip_allowlist", fromIpAllowlistRules(ipAllowlist)); err != nil {
		return diag.Errorf("schema resource data serialization failed: %v", err)
	}

	if omit, ok := d.GetOk("omit_api_key_secret"); ok && omit.(bool) {
		d.Set("api_key_secret", "omitted")
	}

	return nil
}

func resourceApiKeyRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiKey, err := getApiKeyById(d.Id(), meta)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			tflog.Warn(ctx, "Drift Detected: Terraform will remove id from state", map[string]any{"id": d.Id()})
			d.SetId("")

			return nil
		}

		return diag.Errorf("could not get api key: %v", err)
	}

	apiKey.ApiKeySecret = "" // Don't override the api key secret currently in the state.

	if err := writeApiKeyResourceData(apiKey, d); err != nil {
		return diag.Errorf("schema resource data serialization failed: %v", err)
	}

	return nil
}

// Every other attribute forces a new key, so only the ip_allowlist is updated in place.
func resourceApiKeyUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	apiKey, err := apiClient.ApiKeyUpdateIpAllowlist(d.Id(), toIpAllowlistRules(d.Get("ip_allowlist").(*schema.Set).List()))
	if err != nil {
		return diag.Errorf("could not update api key ip_allowlist: %v", err)
	}

	if err := d.Set("ip_allowlist", fromIpAllowlistRules(apiKey.IpAllowlist)); err != nil {
		return diag.Errorf("schema resource data serialization failed: %v", err)
	}

	return nil
}

func resourceApiKeyDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	if err := apiClient.ApiKeyDelete(d.Id()); err != nil {
		return diag.Errorf("could not delete api key: %v", err)
	}

	return nil
}

func getApiKeyById(id string, meta any) (*client.ApiKey, error) {
	apiClient := meta.(client.ApiClientInterface)

	// Cached after the first call, so a refresh still costs one request per key.
	organizationId, err := apiClient.OrganizationId()
	if err != nil {
		return nil, err
	}

	apiKey, err := apiClient.ApiKey(id)
	if err != nil {
		if driftDetected(err) {
			return nil, ErrNotFound
		}

		return nil, err
	}

	// The list was scoped to the provider's organization; GET by id answers for any organization the caller can edit.
	if apiKey.OrganizationId != organizationId {
		return nil, ErrNotFound
	}

	return apiKey, nil
}

func getApiKeyByName(name string, meta any) (*client.ApiKey, error) {
	apiClient := meta.(client.ApiClientInterface)

	apiKeys, err := apiClient.ApiKeys()
	if err != nil {
		return nil, err
	}

	var foundApiKeys []client.ApiKey

	for _, apiKey := range apiKeys {
		if apiKey.Name == name {
			foundApiKeys = append(foundApiKeys, apiKey)
		}
	}

	if len(foundApiKeys) == 0 {
		return nil, fmt.Errorf("api key with name %v %w", name, ErrNotFound)
	}

	if len(foundApiKeys) > 1 {
		return nil, fmt.Errorf("found multiple api keys with name: %s. Use id instead or make sure api key names are unique %v", name, foundApiKeys)
	}

	return &foundApiKeys[0], nil
}

func isApiKeyIdMiss(err error) bool {
	var failedResponseError *http.FailedResponseError

	return errors.Is(err, ErrNotFound) || (errors.As(err, &failedResponseError) && failedResponseError.Forbidden())
}

// Ids are Auth0 user ids (auth0|...), not UUIDs, so the id lookup goes first and a miss falls back to the name.
// A 403 falls back too: a name the id route does not accept (e.g. one holding a "/") can be answered by the gateway.
func getApiKey(ctx context.Context, idOrName string, meta any) (*client.ApiKey, error) {
	tflog.Info(ctx, "Resolving api key by id", map[string]any{"id": idOrName})

	apiKey, err := getApiKeyById(idOrName, meta)
	if err == nil || !isApiKeyIdMiss(err) {
		return apiKey, err
	}

	tflog.Info(ctx, "No api key with this id, resolving api key by name", map[string]any{"name": idOrName})

	return getApiKeyByName(idOrName, meta)
}

func resourceApiKeyImport(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	apiKey, err := getApiKey(ctx, d.Id(), meta)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("api key with id or name %v not found", d.Id())
		}

		return nil, err
	}

	if err := writeApiKeyResourceData(apiKey, d); err != nil {
		return nil, fmt.Errorf("schema resource data serialization failed: %w", err)
	}

	return []*schema.ResourceData{d}, nil
}
