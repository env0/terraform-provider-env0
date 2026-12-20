package env0

import (
	"errors"
	"maps"
	"regexp"
	"testing"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"go.uber.org/mock/gomock"
)

func TestUnitVcsConnectionResource(t *testing.T) {
	t.Parallel()

	resourceType := "env0_vcs_connection"
	resourceName := "test"
	resourceNameImport := resourceType + "." + resourceName
	accessor := resourceAccessor(resourceType, resourceName)

	vcsConnection := client.VcsConnection{
		Id:          uuid.NewString(),
		Name:        "test-connection",
		Type:        "GitHubEnterprise",
		Url:         "https://github.example.com",
		VcsAgentKey: "ENV0_DEFAULT",
	}

	updatedVcsConnection := client.VcsConnection{
		Id:          vcsConnection.Id,
		Name:        "updated-connection",
		Type:        vcsConnection.Type,
		Url:         vcsConnection.Url,
		VcsAgentKey: "custom-agent",
	}

	t.Run("Success", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":          vcsConnection.Name,
						"type":          vcsConnection.Type,
						"url":           vcsConnection.Url,
						"vcs_agent_key": vcsConnection.VcsAgentKey,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", vcsConnection.Id),
						resource.TestCheckResourceAttr(accessor, "name", vcsConnection.Name),
						resource.TestCheckResourceAttr(accessor, "type", vcsConnection.Type),
						resource.TestCheckResourceAttr(accessor, "url", vcsConnection.Url),
						resource.TestCheckResourceAttr(accessor, "vcs_agent_key", vcsConnection.VcsAgentKey),
					),
				},
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":          updatedVcsConnection.Name,
						"type":          updatedVcsConnection.Type,
						"url":           updatedVcsConnection.Url,
						"vcs_agent_key": updatedVcsConnection.VcsAgentKey,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", updatedVcsConnection.Id),
						resource.TestCheckResourceAttr(accessor, "name", updatedVcsConnection.Name),
						resource.TestCheckResourceAttr(accessor, "type", updatedVcsConnection.Type),
						resource.TestCheckResourceAttr(accessor, "url", updatedVcsConnection.Url),
						resource.TestCheckResourceAttr(accessor, "vcs_agent_key", updatedVcsConnection.VcsAgentKey),
					),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				mock.EXPECT().VcsConnectionCreate(gomock.Any()).Times(1).Return(&vcsConnection, nil),
				mock.EXPECT().VcsConnection(vcsConnection.Id).Times(2).Return(&vcsConnection, nil),
				mock.EXPECT().VcsConnectionUpdate(vcsConnection.Id, gomock.Any()).Times(1).Return(&updatedVcsConnection, nil),
				mock.EXPECT().VcsConnection(updatedVcsConnection.Id).Times(2).Return(&updatedVcsConnection, nil),
				mock.EXPECT().VcsConnectionDelete(updatedVcsConnection.Id).Times(1),
			)
		})
	})

	t.Run("Create Failure", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":          vcsConnection.Name,
						"type":          vcsConnection.Type,
						"url":           vcsConnection.Url,
						"vcs_agent_key": vcsConnection.VcsAgentKey,
					}),
					ExpectError: regexp.MustCompile("could not create VCS connection: error"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().VcsConnectionCreate(gomock.Any()).Times(1).Return(nil, errors.New("error"))
		})
	})

	t.Run("Import By Id", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":          vcsConnection.Name,
						"type":          vcsConnection.Type,
						"url":           vcsConnection.Url,
						"vcs_agent_key": vcsConnection.VcsAgentKey,
					}),
				},
				{
					ResourceName:      resourceNameImport,
					ImportState:       true,
					ImportStateId:     vcsConnection.Id,
					ImportStateVerify: true,
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				mock.EXPECT().VcsConnectionCreate(gomock.Any()).Times(1).Return(&vcsConnection, nil),
				mock.EXPECT().VcsConnection(vcsConnection.Id).Times(3).Return(&vcsConnection, nil),
				mock.EXPECT().VcsConnectionDelete(vcsConnection.Id).Times(1),
			)
		})
	})

	t.Run("Import By Name", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":          vcsConnection.Name,
						"type":          vcsConnection.Type,
						"url":           vcsConnection.Url,
						"vcs_agent_key": vcsConnection.VcsAgentKey,
					}),
				},
				{
					ResourceName:      resourceNameImport,
					ImportState:       true,
					ImportStateId:     vcsConnection.Name,
					ImportStateVerify: true,
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				mock.EXPECT().VcsConnectionCreate(gomock.Any()).Times(1).Return(&vcsConnection, nil),
				mock.EXPECT().VcsConnection(vcsConnection.Id).Times(1).Return(&vcsConnection, nil),
				mock.EXPECT().VcsConnections().Times(1).Return([]client.VcsConnection{vcsConnection}, nil),
				mock.EXPECT().VcsConnection(vcsConnection.Id).Times(1).Return(&vcsConnection, nil),
				mock.EXPECT().VcsConnectionDelete(vcsConnection.Id).Times(1),
			)
		})
	})

	t.Run("Import By Name - Multiple Found", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":          vcsConnection.Name,
						"type":          vcsConnection.Type,
						"url":           vcsConnection.Url,
						"vcs_agent_key": vcsConnection.VcsAgentKey,
					}),
				},
				{
					ResourceName:  resourceNameImport,
					ImportState:   true,
					ImportStateId: vcsConnection.Name,
					ExpectError:   regexp.MustCompile("found multiple VCS connections with name: .* Use id instead or make sure VCS connection names are unique"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			duplicateConnection := vcsConnection
			duplicateConnection.Id = "different-id"

			mock.EXPECT().VcsConnectionCreate(gomock.Any()).Times(1).Return(&vcsConnection, nil)
			mock.EXPECT().VcsConnection(vcsConnection.Id).Times(1).Return(&vcsConnection, nil)
			mock.EXPECT().VcsConnections().Times(1).Return(
				[]client.VcsConnection{vcsConnection, duplicateConnection},
				nil,
			)
			mock.EXPECT().VcsConnectionDelete(vcsConnection.Id).Times(1)
		})
	})

	t.Run("Import By Name - Not Found", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":          vcsConnection.Name,
						"type":          vcsConnection.Type,
						"url":           vcsConnection.Url,
						"vcs_agent_key": vcsConnection.VcsAgentKey,
					}),
				},
				{
					ResourceName:  resourceNameImport,
					ImportState:   true,
					ImportStateId: "non-existent-name",
					ExpectError:   regexp.MustCompile("VCS connection with name .* not found"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().VcsConnectionCreate(gomock.Any()).Times(1).Return(&vcsConnection, nil)
			mock.EXPECT().VcsConnection(vcsConnection.Id).Times(1).Return(&vcsConnection, nil)
			mock.EXPECT().VcsConnections().Times(1).Return([]client.VcsConnection{}, nil)
			mock.EXPECT().VcsConnectionDelete(vcsConnection.Id).Times(1)
		})
	})

	identity := client.AzureDevOpsManagedIdentity{
		TenantId:         "tenant-id",
		ClientId:         "client-id",
		OrganizationName: "my-ado-org",
	}

	identityToken := client.GitToken{
		Id:                         "identity-token-id",
		Name:                       "env0 identity (my-ado-org)",
		AzureDevOpsManagedIdentity: &identity,
	}

	azureDevOpsConnection := client.VcsConnection{
		Id:          uuid.NewString(),
		Name:        "ado-connection",
		Type:        "AzureDevOps",
		AccessScope: identityToken.Name,
		TokenId:     identityToken.Id,
	}

	azureDevOpsConfig := map[string]any{
		"name":              azureDevOpsConnection.Name,
		"type":              azureDevOpsConnection.Type,
		"tenant_id":         identity.TenantId,
		"client_id":         identity.ClientId,
		"organization_name": identity.OrganizationName,
	}

	azureDevOpsCreatePayload := client.VcsConnectionCreatePayload{
		Name:    azureDevOpsConnection.Name,
		Type:    azureDevOpsConnection.Type,
		TokenId: identityToken.Id,
	}

	t.Run("Azure DevOps managed identity", func(t *testing.T) {
		renamedConnection := azureDevOpsConnection
		renamedConnection.Id = uuid.NewString()
		renamedConnection.Name = "renamed-ado-connection"

		renamedConfig := maps.Clone(azureDevOpsConfig)
		renamedConfig["name"] = renamedConnection.Name

		renamedCreatePayload := azureDevOpsCreatePayload
		renamedCreatePayload.Name = renamedConnection.Name

		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, azureDevOpsConfig),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", azureDevOpsConnection.Id),
						resource.TestCheckResourceAttr(accessor, "name", azureDevOpsConnection.Name),
						resource.TestCheckResourceAttr(accessor, "type", azureDevOpsConnection.Type),
						resource.TestCheckResourceAttr(accessor, "tenant_id", identity.TenantId),
						resource.TestCheckResourceAttr(accessor, "client_id", identity.ClientId),
						resource.TestCheckResourceAttr(accessor, "organization_name", identity.OrganizationName),
						resource.TestCheckNoResourceAttr(accessor, "url"),
					),
				},
				{
					// The API takes no changes to an Azure DevOps connection, so a rename replaces it.
					Config: resourceConfigCreate(resourceType, resourceName, renamedConfig),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", renamedConnection.Id),
						resource.TestCheckResourceAttr(accessor, "name", renamedConnection.Name),
					),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().GitToken(identityToken.Id).AnyTimes().Return(&identityToken, nil)
			mock.EXPECT().VcsConnection(azureDevOpsConnection.Id).AnyTimes().Return(&azureDevOpsConnection, nil)
			mock.EXPECT().VcsConnection(renamedConnection.Id).AnyTimes().Return(&renamedConnection, nil)

			gomock.InOrder(
				mock.EXPECT().AzureDevOpsManagedIdentityTokenCreate(identity).Times(1).Return(&identityToken, nil),
				mock.EXPECT().VcsConnectionCreate(azureDevOpsCreatePayload).Times(1).Return(&azureDevOpsConnection, nil),
				mock.EXPECT().VcsConnectionDelete(azureDevOpsConnection.Id).Times(1),
				mock.EXPECT().AzureDevOpsManagedIdentityTokenCreate(identity).Times(1).Return(&identityToken, nil),
				mock.EXPECT().VcsConnectionCreate(renamedCreatePayload).Times(1).Return(&renamedConnection, nil),
				mock.EXPECT().VcsConnectionDelete(renamedConnection.Id).Times(1),
			)
		})
	})

	t.Run("Azure DevOps - Import By Id", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, azureDevOpsConfig),
				},
				{
					ResourceName:      resourceNameImport,
					ImportState:       true,
					ImportStateId:     azureDevOpsConnection.Id,
					ImportStateVerify: true,
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().AzureDevOpsManagedIdentityTokenCreate(identity).Times(1).Return(&identityToken, nil)
			mock.EXPECT().VcsConnectionCreate(azureDevOpsCreatePayload).Times(1).Return(&azureDevOpsConnection, nil)
			mock.EXPECT().VcsConnection(azureDevOpsConnection.Id).AnyTimes().Return(&azureDevOpsConnection, nil)
			mock.EXPECT().GitToken(identityToken.Id).AnyTimes().Return(&identityToken, nil)
			mock.EXPECT().VcsConnectionDelete(azureDevOpsConnection.Id).Times(1)
		})
	})

	for _, oauth := range []struct {
		name    string
		tokenId string
	}{
		{name: "token without a managed identity", tokenId: "oauth-token-id"},
		{name: "no token", tokenId: ""},
	} {
		t.Run("Azure DevOps - Import OAuth Connection - "+oauth.name, func(t *testing.T) {
			oauthConnection := azureDevOpsConnection
			oauthConnection.Id = uuid.NewString()
			oauthConnection.TokenId = oauth.tokenId

			testCase := resource.TestCase{
				Steps: []resource.TestStep{
					{
						Config: resourceConfigCreate(resourceType, resourceName, azureDevOpsConfig),
					},
					{
						ResourceName:  resourceNameImport,
						ImportState:   true,
						ImportStateId: oauthConnection.Id,
						ExpectError:   regexp.MustCompile("this resource manages only Azure DevOps managed identity connections"),
					},
				},
			}

			runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
				mock.EXPECT().AzureDevOpsManagedIdentityTokenCreate(identity).Times(1).Return(&identityToken, nil)
				mock.EXPECT().VcsConnectionCreate(azureDevOpsCreatePayload).Times(1).Return(&azureDevOpsConnection, nil)
				mock.EXPECT().VcsConnection(azureDevOpsConnection.Id).AnyTimes().Return(&azureDevOpsConnection, nil)
				mock.EXPECT().GitToken(identityToken.Id).AnyTimes().Return(&identityToken, nil)
				mock.EXPECT().VcsConnection(oauthConnection.Id).Times(1).Return(&oauthConnection, nil)

				if oauth.tokenId != "" {
					mock.EXPECT().GitToken(oauth.tokenId).Times(1).Return(&client.GitToken{Id: oauth.tokenId}, nil)
				}

				mock.EXPECT().VcsConnectionDelete(azureDevOpsConnection.Id).Times(1)
			})
		})
	}

	t.Run("Azure DevOps - Token Create Failure", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config:      resourceConfigCreate(resourceType, resourceName, azureDevOpsConfig),
					ExpectError: regexp.MustCompile("could not create the Azure DevOps managed identity token: error"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().AzureDevOpsManagedIdentityTokenCreate(identity).Times(1).Return(nil, errors.New("error"))
		})
	})

	for _, invalid := range []struct {
		name        string
		config      map[string]any
		expectError string
	}{
		{
			name:        "Azure DevOps without a managed identity",
			config:      map[string]any{"type": "AzureDevOps"},
			expectError: "tenant_id is required for type AzureDevOps",
		},
		{
			name: "Azure DevOps with a URL",
			config: map[string]any{
				"type":              "AzureDevOps",
				"url":               "https://dev.azure.com/my-ado-org",
				"tenant_id":         identity.TenantId,
				"client_id":         identity.ClientId,
				"organization_name": identity.OrganizationName,
			},
			expectError: "conflicts with url",
		},
		{
			name:        "Azure DevOps with part of a managed identity",
			config:      map[string]any{"type": "AzureDevOps", "tenant_id": identity.TenantId},
			expectError: "all of `client_id,organization_name,tenant_id` must be specified",
		},
		{
			name:        "Self-hosted without a URL",
			config:      map[string]any{"type": "GitHubEnterprise", "name": "github-enterprise"},
			expectError: "url is required for type GitHubEnterprise",
		},
		{
			name:        "Self-hosted without a name",
			config:      map[string]any{"type": "GitHubEnterprise", "url": "https://github.example.com"},
			expectError: "name is required for type GitHubEnterprise",
		},
	} {
		t.Run(invalid.name, func(t *testing.T) {
			testCase := resource.TestCase{
				Steps: []resource.TestStep{
					{
						Config:      resourceConfigCreate(resourceType, resourceName, invalid.config),
						ExpectError: regexp.MustCompile(invalid.expectError),
					},
				},
			}

			runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {})
		})
	}
}
