package env0

import (
	"regexp"
	"testing"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/env0/terraform-provider-env0/client/http"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestApiKeyDataSource(t *testing.T) {
	t.Parallel()

	apiKey := client.ApiKey{
		Id:             "id0",
		Name:           "name0",
		ApiKeyId:       "keyid0",
		ApiKeySecret:   "secret0",
		OrganizationId: "org",
		IpAllowlist: []client.IpAllowlistRule{
			{Type: "range", Start: "198.51.100.40", End: "198.51.100.60", Family: "ipv4"},
		},
	}

	otherApiKey := client.ApiKey{
		Id:             "id1",
		Name:           "name1",
		ApiKeyId:       "keyid1",
		ApiKeySecret:   "secret1",
		OrganizationId: "org",
	}

	apiKeyFieldsByName := map[string]any{"name": apiKey.Name}
	apiKeyFieldsById := map[string]any{"id": apiKey.Id}

	resourceType := "env0_api_key"
	resourceName := "test_api_key"
	accessor := dataSourceAccessor(resourceType, resourceName)

	getValidTestCase := func(input map[string]any) resource.TestCase {
		return resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: dataSourceConfigCreate(resourceType, resourceName, input),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", apiKey.Id),
						resource.TestCheckResourceAttr(accessor, "name", apiKey.Name),
						resource.TestCheckResourceAttr(accessor, "api_key_id", apiKey.ApiKeyId),
						resource.TestCheckResourceAttr(accessor, "ip_allowlist.#", "1"),
						resource.TestCheckTypeSetElemAttr(accessor, "ip_allowlist.*", "198.51.100.40-198.51.100.60"),
					),
				},
			},
		}
	}

	getErrorTestCase := func(input map[string]any, expectedError string) resource.TestCase {
		return resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config:      dataSourceConfigCreate(resourceType, resourceName, input),
					ExpectError: regexp.MustCompile(expectedError),
				},
			},
		}
	}

	mockListApiKeysCall := func(returnValue []client.ApiKey) func(mockFunc *client.MockApiClientInterface) {
		return func(mock *client.MockApiClientInterface) {
			mock.EXPECT().ApiKeys().AnyTimes().Return(returnValue, nil)
		}
	}

	t.Run("By ID", func(t *testing.T) {
		runUnitTest(t,
			getValidTestCase(apiKeyFieldsById),
			func(mock *client.MockApiClientInterface) {
				mock.EXPECT().OrganizationId().AnyTimes().Return("org", nil)
				mock.EXPECT().ApiKey(apiKey.Id).MinTimes(1).Return(&apiKey, nil)
			},
		)
	})

	t.Run("By Name", func(t *testing.T) {
		runUnitTest(t,
			getValidTestCase(apiKeyFieldsByName),
			mockListApiKeysCall([]client.ApiKey{apiKey, otherApiKey}),
		)
	})

	t.Run("Throw error when no name or id is supplied", func(t *testing.T) {
		runUnitTest(t,
			getErrorTestCase(map[string]any{}, "one of `id,name` must be specified"),
			func(mock *client.MockApiClientInterface) {},
		)
	})

	t.Run("Throw error when by name and more than one api key exists", func(t *testing.T) {
		runUnitTest(t,
			getErrorTestCase(apiKeyFieldsByName, "found multiple api keys"),
			mockListApiKeysCall([]client.ApiKey{apiKey, otherApiKey, apiKey}),
		)
	})

	t.Run("Throw error when by name and no api key found with that name", func(t *testing.T) {
		runUnitTest(t,
			getErrorTestCase(apiKeyFieldsByName, "not found"),
			mockListApiKeysCall([]client.ApiKey{otherApiKey}),
		)
	})

	t.Run("Throw error when by id and no api key found with that id", func(t *testing.T) {
		runUnitTest(t,
			getErrorTestCase(apiKeyFieldsById, "could not read api key: not found"),
			func(mock *client.MockApiClientInterface) {
				mock.EXPECT().OrganizationId().AnyTimes().Return("org", nil)
				mock.EXPECT().ApiKey(apiKey.Id).Times(1).Return(nil, http.NewMockFailedResponseError(404))
			},
		)
	})

	t.Run("Throw error when by id and the api key is in another organization", func(t *testing.T) {
		runUnitTest(t,
			getErrorTestCase(apiKeyFieldsById, "could not read api key: not found"),
			func(mock *client.MockApiClientInterface) {
				mock.EXPECT().OrganizationId().AnyTimes().Return("other-org", nil)
				mock.EXPECT().ApiKey(apiKey.Id).Times(1).Return(&apiKey, nil)
			},
		)
	})
}
