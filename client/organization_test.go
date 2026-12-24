package client_test

import (
	"encoding/json"
	"errors"
	"sync"

	. "github.com/env0/terraform-provider-env0/client"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
)

var _ = Describe("Organization", func() {
	mockOrganization := Organization{
		Id:   organizationId,
		Name: "env0 🦄",
	}

	mockDefaultOrganization := Organization{
		Id:   defaultOrganizationId,
		Name: "default",
	}

	Describe("Organization", func() {
		var (
			organization Organization
			err          error
		)

		Describe("Success", func() {
			BeforeEach(func() {
				organizationsResult := []Organization{mockOrganization}
				httpCall = mockHttpClient.EXPECT().
					Get("/organizations", nil, gomock.Any()).
					Do(func(path string, request any, response *[]Organization) {
						*response = organizationsResult
					})

				organization, err = apiClient.Organization()
			})

			It("Should send GET request once", func() {
				httpCall.Times(1)
			})

			It("Should return organization", func() {
				Expect(organization).Should(Equal(mockOrganization))
				Expect(err).Should(BeNil())
			})
		})

		Describe("Default Organization", func() {
			BeforeEach(func() {
				organizationsResult := []Organization{mockOrganization, mockDefaultOrganization}
				httpCall = mockHttpClient.EXPECT().
					Get("/organizations", nil, gomock.Any()).
					Do(func(path string, request any, response *[]Organization) {
						*response = organizationsResult
					})

				organization, err = apiClient.Organization()
			})

			It("Should send GET request once", func() {
				httpCall.Times(1)
			})

			It("Should return organization", func() {
				Expect(organization).Should(Equal(mockDefaultOrganization))
				Expect(err).Should(BeNil())
			})
		})

		Describe("Failure", func() {
			It("On error from server return the error", func() {
				expectedErr := errors.New("some error")
				httpCall = mockHttpClient.EXPECT().
					Get("/organizations", nil, gomock.Any()).
					Return(expectedErr)

				_, err = apiClient.Organization()
				Expect(expectedErr).Should(Equal(err))
			})

			It("On too many organizations return error", func() {
				organizationsResult := []Organization{mockOrganization, mockOrganization}
				httpCall = mockHttpClient.EXPECT().
					Get("/organizations", nil, gomock.Any()).
					Do(func(path string, request any, response *[]Organization) {
						*response = organizationsResult
					})

				_, err = apiClient.Organization()
				Expect(err).ShouldNot(BeNil())
				Expect(err.Error()).Should(Equal("the api key is not assigned to organization id: " + defaultOrganizationId))
			})
		})
	})

	Describe("OrganizationId", func() {
		It("Should send one GET for concurrent first calls", func() {
			mockOrganizationIdCall().Times(1)

			var wg sync.WaitGroup

			for range 20 {
				wg.Go(func() {
					defer GinkgoRecover()

					id, err := apiClient.OrganizationId()
					Expect(err).To(BeNil())
					Expect(id).To(Equal(organizationId))
				})
			}

			wg.Wait()
		})
	})

	Describe("OrganizationPolicyUpdate", func() {
		hour12 := "12-h"
		t := true
		updatedMockOrganization := mockOrganization
		updatedMockOrganization.DoNotConsiderMergeCommitsForPrPlans = true
		updatedMockOrganization.EnableOidc = true
		updatedMockOrganization.EnforcePrCommenterPermissions = true
		updatedMockOrganization.AllowMergeableBypassForPrApply = true
		updatedMockOrganization.DefaultTtl = &hour12

		var (
			updatedOrganization *Organization
			err                 error
		)

		Describe("Success", func() {
			BeforeEach(func() {
				mockOrganizationIdCall()

				updateOrganizationPolicyPayload := OrganizationPolicyUpdatePayload{
					DefaultTtl:                          &hour12,
					DoNotConsiderMergeCommitsForPrPlans: &t,
					EnableOidc:                          &t,
					EnforcePrCommenterPermissions:       &t,
					AllowMergeableBypassForPrApply:      &t,
				}

				httpCall = mockHttpClient.EXPECT().
					Post("/organizations/"+organizationId+"/policies", updateOrganizationPolicyPayload, gomock.Any()).
					Do(func(path string, request any, response *Organization) {
						*response = updatedMockOrganization
					})

				updatedOrganization, err = apiClient.OrganizationPolicyUpdate(updateOrganizationPolicyPayload)
			})

			It("Should send Post request with expected payload", func() {
				httpCall.Times(1)
			})

			It("Should not return an error", func() {
				Expect(err).To(BeNil())
			})

			It("Should return organization received from API", func() {
				Expect(*updatedOrganization).To(Equal(updatedMockOrganization))
			})
		})
	})

	Describe("Empty string is passed as null", func() {
		updatedMockOrganization := mockOrganization
		updatedMockOrganization.DefaultTtl = nil
		updatedMockOrganization.MaxTtl = nil

		var (
			updatedOrganization *Organization
			err                 error
		)

		emptyString := ""

		BeforeEach(func() {
			mockOrganizationIdCall()

			originalUpdatePayload := OrganizationPolicyUpdatePayload{
				DefaultTtl: &emptyString,
				MaxTtl:     &emptyString,
			}

			sentUpdatePayload := OrganizationPolicyUpdatePayload{
				DefaultTtl: nil,
				MaxTtl:     nil,
			}

			httpCall = mockHttpClient.EXPECT().
				Post("/organizations/"+organizationId+"/policies", sentUpdatePayload, gomock.Any()).
				Do(func(path string, request any, response *Organization) {
					*response = updatedMockOrganization
				}).Times(1)

			updatedOrganization, err = apiClient.OrganizationPolicyUpdate(originalUpdatePayload)
		})

		It("Should not return an error", func() {
			Expect(err).To(BeNil())
		})

		It("Should return organization received from API", func() {
			Expect(*updatedOrganization).To(Equal(updatedMockOrganization))
		})
	})

	Describe("IP allowlist", func() {
		It("Should decode rules without their stamps", func() {
			response := `{"id":"id","ipAllowlist":[` +
				`{"type":"subnet","network":"198.51.100.0","prefix":24,"family":"ipv4","description":"Office","addedBy":"user","addedAt":"2026-01-01T00:00:00Z"},` +
				`{"type":"address","address":"198.51.100.7","family":"ipv4","action":"deny","addedBy":"user","addedAt":"2026-01-01T00:00:00Z"}]}`

			var organization Organization

			Expect(json.Unmarshal([]byte(response), &organization)).To(Succeed())

			prefix := 24
			Expect(organization.IpAllowlist).To(Equal([]IpAllowlistRule{
				{Type: "subnet", Network: "198.51.100.0", Prefix: &prefix, Family: "ipv4", Description: "Office"},
				{Type: "address", Address: "198.51.100.7", Family: "ipv4", Action: "deny"},
			}))
		})

		It("Should send an action only for a rule that has one", func() {
			body, err := json.Marshal([]IpAllowlistRule{
				{Type: "address", Address: "198.51.100.7", Family: "ipv4"},
				{Type: "address", Address: "198.51.100.8", Family: "ipv4", Action: "deny"},
			})

			Expect(err).To(BeNil())
			Expect(string(body)).To(MatchJSON(`[{"type":"address","address":"198.51.100.7","family":"ipv4"},` +
				`{"type":"address","address":"198.51.100.8","family":"ipv4","action":"deny"}]`))
		})

		It("Should leave out a nil list and send an empty one", func() {
			keep, err := json.Marshal(OrganizationPolicyUpdatePayload{})
			Expect(err).To(BeNil())
			Expect(string(keep)).ToNot(ContainSubstring("ipAllowlist"))

			cleared, err := json.Marshal(OrganizationPolicyUpdatePayload{IpAllowlist: []IpAllowlistRule{}})
			Expect(err).To(BeNil())
			Expect(string(cleared)).To(ContainSubstring(`"ipAllowlist":[]`))
		})
	})

	DescribeTable("Refused organization fails instead of returning empty settings",
		func(flag string, message string) {
			httpCall = mockHttpClient.EXPECT().
				Get("/organizations", gomock.Nil(), gomock.Any()).
				Do(func(path string, params any, response *[]Organization) {
					Expect(json.Unmarshal([]byte(`[{"id":"id","name":"name","`+flag+`":true}]`), response)).To(Succeed())
				}).Times(1)

			_, err := apiClient.Organization()

			Expect(err).To(MatchError(message))
		},
		Entry("IP allowlist", "ipBlocked", "env0 refuses calls from this IP: it is not in the IP allowlist of organization id"),
		Entry("Require SSO", "ssoRequired", "env0 refuses this personal API key: organization id requires SSO, and the key's owner does not sign in through it"),
	)

	Describe("OrganizationIpAccessCheck", func() {
		rules := []IpAllowlistRule{{Type: "address", Address: "198.51.100.7", Family: "ipv4", Action: "deny"}}

		expectCheck := func() *gomock.Call {
			mockOrganizationIdCall()

			return mockHttpClient.EXPECT().
				Post("/organizations/"+organizationId+"/ip-access/check", OrganizationIpAccessCheckPayload{Rules: rules}, gomock.Any())
		}

		It("Should return the caller's IP and the answer", func() {
			expected := OrganizationIpAccessCheck{Ip: "203.0.113.7", Allowed: true}
			httpCall = expectCheck().Do(func(path string, request any, response *OrganizationIpAccessCheck) {
				*response = expected
			}).Times(1)

			result, err := apiClient.OrganizationIpAccessCheck(rules)

			Expect(err).To(BeNil())
			Expect(*result).To(Equal(expected))
		})

		It("Should return the server error", func() {
			expectedErr := errors.New("some error")
			httpCall = expectCheck().Return(expectedErr).Times(1)

			result, err := apiClient.OrganizationIpAccessCheck(rules)

			Expect(result).To(BeNil())
			Expect(err).To(Equal(expectedErr))
		})
	})

	Describe("OrganizationUserUpdateRole", func() {
		userId := "userId"
		roleId := "roleId"

		var err error

		Describe("Success", func() {
			BeforeEach(func() {
				mockOrganizationIdCall()

				httpCall = mockHttpClient.EXPECT().
					Put("/organizations/"+organizationId+"/users/"+userId+"/role", roleId, nil)

				err = apiClient.OrganizationUserUpdateRole(userId, roleId)
			})

			It("Should send Post request with expected payload", func() {
				httpCall.Times(1)
			})

			It("Should not return an error", func() {
				Expect(err).To(BeNil())
			})
		})
	})
})
