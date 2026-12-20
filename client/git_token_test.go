package client_test

import (
	. "github.com/env0/terraform-provider-env0/client"
	"github.com/jinzhu/copier"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
)

var _ = Describe("GitToken Client", func() {
	mockGitToken := GitToken{
		Id:             "id",
		Name:           "name",
		Value:          "value",
		OrganizationId: organizationId,
	}

	Describe("Get Single GitToken", func() {
		var returnedGitToken *GitToken

		BeforeEach(func() {
			httpCall = mockHttpClient.EXPECT().
				Get("/tokens/"+mockGitToken.Id, gomock.Nil(), gomock.Any()).
				Do(func(path string, request any, response *GitToken) {
					*response = mockGitToken
				})
			returnedGitToken, _ = apiClient.GitToken(mockGitToken.Id)
		})

		It("Should send GET request", func() {
			httpCall.Times(1)
		})

		It("Should return GitToken", func() {
			Expect(*returnedGitToken).To(Equal(mockGitToken))
		})
	})

	Describe("Get All GitTokens", func() {
		var returnedGitTokens []GitToken

		mockGitTokens := []GitToken{mockGitToken}

		BeforeEach(func() {
			mockOrganizationIdCall()

			httpCall = mockHttpClient.EXPECT().
				Get("/tokens", map[string]string{"organizationId": organizationId, "type": "GIT"}, gomock.Any()).
				Do(func(path string, request any, response *[]GitToken) {
					*response = mockGitTokens
				})
			returnedGitTokens, _ = apiClient.GitTokens()
		})

		It("Should get organization id", func() {
			organizationIdCall.Times(1)
		})

		It("Should send GET request", func() {
			httpCall.Times(1)
		})

		It("Should return GitTokens", func() {
			Expect(returnedGitTokens).To(Equal(mockGitTokens))
		})
	})

	Describe("Create GitToken", func() {
		var (
			createdGitToken *GitToken
			err             error
		)

		BeforeEach(func() {
			mockOrganizationIdCall()

			createGitTokenPayload := GitTokenCreatePayload{}
			_ = copier.Copy(&createGitTokenPayload, &mockGitToken)

			expectedCreateRequest := GitTokenCreatePayloadWith{
				GitTokenCreatePayload: createGitTokenPayload,
				OrganizationId:        organizationId,
				Type:                  "GIT",
			}

			httpCall = mockHttpClient.EXPECT().
				Post("/tokens", expectedCreateRequest, gomock.Any()).
				Do(func(path string, request any, response *GitToken) {
					*response = mockGitToken
				})

			createdGitToken, err = apiClient.GitTokenCreate(createGitTokenPayload)
		})

		It("Should get organization id", func() {
			organizationIdCall.Times(1)
		})

		It("Should send POST request with params", func() {
			httpCall.Times(1)
		})

		It("Should not return error", func() {
			Expect(err).To(BeNil())
		})

		It("Should return created GitToken", func() {
			Expect(*createdGitToken).To(Equal(mockGitToken))
		})
	})

	Describe("Create Azure DevOps managed identity token", func() {
		var (
			createdGitToken *GitToken
			err             error
		)

		identity := AzureDevOpsManagedIdentity{
			TenantId:         "tenant-id",
			ClientId:         "client-id",
			OrganizationName: "my-ado-org",
		}

		mockIdentityToken := GitToken{
			Id:                         "identity-token-id",
			Name:                       "env0 identity (my-ado-org)",
			OrganizationId:             organizationId,
			AzureDevOpsManagedIdentity: &identity,
		}

		BeforeEach(func() {
			mockOrganizationIdCall()

			expectedCreateRequest := AzureDevOpsManagedIdentityTokenCreatePayload{
				GitProvider:     "AzureDevOps",
				OrganizationId:  organizationId,
				ManagedIdentity: identity,
			}

			httpCall = mockHttpClient.EXPECT().
				Post("/tokens/git", expectedCreateRequest, gomock.Any()).
				Do(func(path string, request any, response *GitToken) {
					*response = mockIdentityToken
				})

			createdGitToken, err = apiClient.AzureDevOpsManagedIdentityTokenCreate(identity)
		})

		It("Should get organization id", func() {
			organizationIdCall.Times(1)
		})

		It("Should send POST request to /tokens/git with the managed identity", func() {
			httpCall.Times(1)
		})

		It("Should not return error", func() {
			Expect(err).To(BeNil())
		})

		It("Should return the created token", func() {
			Expect(*createdGitToken).To(Equal(mockIdentityToken))
		})
	})

	Describe("Update GitToken", func() {
		var (
			updatedGitToken *GitToken
			err             error
		)

		BeforeEach(func() {
			mockOrganizationIdCall()

			updateGitTokenPayload := GitTokenUpdatePayload{Value: "new-value"}

			expectedUpdateRequest := GitTokenUpdatePayloadWith{
				GitTokenUpdatePayload: updateGitTokenPayload,
				OrganizationId:        organizationId,
			}

			httpCall = mockHttpClient.EXPECT().
				Put("/tokens/"+mockGitToken.Id, expectedUpdateRequest, gomock.Any()).
				Do(func(path string, request any, response *GitToken) {
					*response = mockGitToken
				})

			updatedGitToken, err = apiClient.GitTokenUpdate(mockGitToken.Id, updateGitTokenPayload)
		})

		It("Should get organization id", func() {
			organizationIdCall.Times(1)
		})

		It("Should send PUT request with params", func() {
			httpCall.Times(1)
		})

		It("Should not return error", func() {
			Expect(err).To(BeNil())
		})

		It("Should return updated GitToken", func() {
			Expect(*updatedGitToken).To(Equal(mockGitToken))
		})
	})

	Describe("Delete GitToken", func() {
		var err error

		BeforeEach(func() {
			httpCall = mockHttpClient.EXPECT().Delete("/tokens/"+mockGitToken.Id, nil)
			err = apiClient.GitTokenDelete(mockGitToken.Id)
		})

		It("Should send DELETE request with GitToken id", func() {
			httpCall.Times(1)
		})

		It("Should not return error", func() {
			Expect(err).To(BeNil())
		})
	})
})
