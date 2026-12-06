package env0

import (
	"errors"
	"regexp"
	"testing"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"go.uber.org/mock/gomock"
)

func TestUnitGitTokenResource(t *testing.T) {
	t.Parallel()

	resourceType := "env0_git_token"
	resourceName := "test"
	resourceNameImport := resourceType + "." + resourceName
	accessor := resourceAccessor(resourceType, resourceName)

	gitToken := client.GitToken{
		Id:             uuid.NewString(),
		Name:           "name",
		Value:          "value",
		OrganizationId: "org",
	}

	updatedGitToken := client.GitToken{
		Id:             gitToken.Id,
		Name:           "name",
		Value:          "value2",
		OrganizationId: "org",
	}

	renamedGitToken := client.GitToken{
		Id:             "id2",
		Name:           "name2",
		Value:          "value",
		OrganizationId: "org",
	}

	t.Run("Success", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  gitToken.Name,
						"value": gitToken.Value,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", gitToken.Id),
						resource.TestCheckResourceAttr(accessor, "name", gitToken.Name),
						resource.TestCheckResourceAttr(accessor, "value", gitToken.Value),
					),
				},
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  updatedGitToken.Name,
						"value": updatedGitToken.Value,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", gitToken.Id),
						resource.TestCheckResourceAttr(accessor, "name", updatedGitToken.Name),
						resource.TestCheckResourceAttr(accessor, "value", updatedGitToken.Value),
					),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				mock.EXPECT().GitTokenCreate(client.GitTokenCreatePayload{
					Name:  gitToken.Name,
					Value: gitToken.Value,
				}).Times(1).Return(&gitToken, nil),
				mock.EXPECT().GitToken(gitToken.Id).Times(2).Return(&gitToken, nil),
				mock.EXPECT().GitTokenUpdate(gitToken.Id, client.GitTokenUpdatePayload{
					Value: updatedGitToken.Value,
				}).Times(1).Return(&updatedGitToken, nil),
				mock.EXPECT().GitToken(gitToken.Id).Times(2).Return(&updatedGitToken, nil),
				mock.EXPECT().GitTokenDelete(gitToken.Id).Times(1),
			)
		})
	})

	t.Run("Name Change Replaces", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  gitToken.Name,
						"value": gitToken.Value,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", gitToken.Id),
						resource.TestCheckResourceAttr(accessor, "name", gitToken.Name),
					),
				},
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  renamedGitToken.Name,
						"value": renamedGitToken.Value,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", renamedGitToken.Id),
						resource.TestCheckResourceAttr(accessor, "name", renamedGitToken.Name),
					),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				mock.EXPECT().GitTokenCreate(client.GitTokenCreatePayload{
					Name:  gitToken.Name,
					Value: gitToken.Value,
				}).Times(1).Return(&gitToken, nil),
				mock.EXPECT().GitToken(gitToken.Id).Times(2).Return(&gitToken, nil),
				mock.EXPECT().GitTokenDelete(gitToken.Id).Times(1),
				mock.EXPECT().GitTokenCreate(client.GitTokenCreatePayload{
					Name:  renamedGitToken.Name,
					Value: renamedGitToken.Value,
				}).Times(1).Return(&renamedGitToken, nil),
				mock.EXPECT().GitToken(renamedGitToken.Id).Times(1).Return(&renamedGitToken, nil),
				mock.EXPECT().GitTokenDelete(renamedGitToken.Id).Times(1),
			)
		})
	})

	t.Run("Update Failure", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  gitToken.Name,
						"value": gitToken.Value,
					}),
				},
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  updatedGitToken.Name,
						"value": updatedGitToken.Value,
					}),
					ExpectError: regexp.MustCompile("could not update git token: error"),
				},
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  updatedGitToken.Name,
						"value": updatedGitToken.Value,
					}),
					Check: resource.TestCheckResourceAttr(accessor, "value", updatedGitToken.Value),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				mock.EXPECT().GitTokenCreate(client.GitTokenCreatePayload{
					Name:  gitToken.Name,
					Value: gitToken.Value,
				}).Times(1).Return(&gitToken, nil),
				mock.EXPECT().GitToken(gitToken.Id).Times(2).Return(&gitToken, nil),
				mock.EXPECT().GitTokenUpdate(gitToken.Id, client.GitTokenUpdatePayload{
					Value: updatedGitToken.Value,
				}).Times(1).Return(nil, errors.New("error")),
				mock.EXPECT().GitToken(gitToken.Id).Times(1).Return(&gitToken, nil),
				mock.EXPECT().GitTokenUpdate(gitToken.Id, client.GitTokenUpdatePayload{
					Value: updatedGitToken.Value,
				}).Times(1).Return(&updatedGitToken, nil),
				mock.EXPECT().GitToken(gitToken.Id).Times(2).Return(&updatedGitToken, nil),
				mock.EXPECT().GitTokenDelete(gitToken.Id).Times(1),
			)
		})
	})

	t.Run("Create Failure", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  gitToken.Name,
						"value": gitToken.Value,
					}),
					ExpectError: regexp.MustCompile("could not create git token: error"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().GitTokenCreate(client.GitTokenCreatePayload{
				Name:  gitToken.Name,
				Value: gitToken.Value,
			}).Times(1).Return(nil, errors.New("error"))
		})
	})

	t.Run("Import By Name", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  gitToken.Name,
						"value": gitToken.Value,
					}),
				},
				{
					ResourceName:            resourceNameImport,
					ImportState:             true,
					ImportStateId:           gitToken.Name,
					ImportStateVerify:       true,
					ImportStateVerifyIgnore: []string{"value"},
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().GitTokenCreate(client.GitTokenCreatePayload{
				Name:  gitToken.Name,
				Value: gitToken.Value,
			}).Times(1).Return(&gitToken, nil)
			mock.EXPECT().GitTokens().Times(1).Return([]client.GitToken{gitToken}, nil)
			mock.EXPECT().GitToken(gitToken.Id).Times(2).Return(&gitToken, nil)
			mock.EXPECT().GitTokenDelete(gitToken.Id).Times(1)
		})
	})

	t.Run("Import By Id", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"name":  gitToken.Name,
						"value": gitToken.Value,
					}),
				},
				{
					ResourceName:            resourceNameImport,
					ImportState:             true,
					ImportStateId:           gitToken.Id,
					ImportStateVerify:       true,
					ImportStateVerifyIgnore: []string{"value"},
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().GitTokenCreate(client.GitTokenCreatePayload{
				Name:  gitToken.Name,
				Value: gitToken.Value,
			}).Times(1).Return(&gitToken, nil)
			mock.EXPECT().GitToken(gitToken.Id).Times(3).Return(&gitToken, nil)
			mock.EXPECT().GitTokenDelete(gitToken.Id).Times(1)
		})
	})
}
