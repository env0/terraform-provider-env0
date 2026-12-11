package client_test

import (
	"encoding/json"
	"errors"
	"strconv"
	"sync"

	. "github.com/env0/terraform-provider-env0/client"
	"github.com/jinzhu/copier"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
	"go.uber.org/mock/gomock"
)

var _ = Describe("Templates Client", func() {
	mockTemplate := Template{
		Id:         "template-id",
		Name:       "template-name",
		Repository: "https://re.po",
	}

	Describe("TemplateCreatePayload", func() {
		DescribeTable("Github Installation Id",
			func(value int, expected types.GomegaMatcher) {
				payload := TemplateCreatePayload{
					GithubInstallationId: value,
				}
				jsonPayload, _ := json.Marshal(payload)

				var parsedPayload map[string]any

				_ = json.Unmarshal(jsonPayload, &parsedPayload)
				Expect(parsedPayload["githubInstallationId"]).To(expected)
			},
			Entry("Has value", 123, BeEquivalentTo(123)),
			Entry("No value", nil, BeNil()),
		)

		DescribeTable("Tags",
			func(tags *Tags, expectedJson string) {
				jsonPayload, _ := json.Marshal(TemplateCreatePayload{Tags: tags})

				var parsedPayload map[string]json.RawMessage

				_ = json.Unmarshal(jsonPayload, &parsedPayload)
				Expect(string(parsedPayload["tags"])).To(Equal(expectedJson))
			},
			Entry("Nil leaves the field out", nil, ""),
			Entry("Empty clears the tags", &Tags{}, "{}"),
			Entry("Has values", &Tags{"team": {"eng", "payments"}}, `{"team":["eng","payments"]}`),
		)
	})

	Describe("Template", func() {
		var returnedTemplate Template

		BeforeEach(func() {
			httpCall = mockHttpClient.EXPECT().
				Get("/blueprints/"+mockTemplate.Id, gomock.Nil(), gomock.Any()).
				Do(func(path string, request any, response *Template) {
					*response = mockTemplate
				})
			returnedTemplate, _ = apiClient.Template(mockTemplate.Id)
		})

		It("Should send GET request", func() {
			httpCall.Times(1)
		})

		It("Should return template", func() {
			Expect(returnedTemplate).To(Equal(mockTemplate))
		})
	})

	It("Template should not be cached", func() {
		mockHttpClient.EXPECT().Get("/blueprints/"+mockTemplate.Id, gomock.Nil(), gomock.Any()).Times(2)

		_, _ = apiClient.Template(mockTemplate.Id)
		_, _ = apiClient.Template(mockTemplate.Id)
	})

	Describe("CachedTemplate", func() {
		mockGet := func(id string) *gomock.Call {
			return mockHttpClient.EXPECT().
				Get("/blueprints/"+id, gomock.Nil(), gomock.Any()).
				Do(func(path string, request any, response *Template) {
					*response = mockTemplate
				})
		}

		It("Should send one GET request for repeated reads", func() {
			mockGet(mockTemplate.Id).Times(1)

			for range 3 {
				template, err := apiClient.CachedTemplate(mockTemplate.Id)
				Expect(err).To(BeNil())
				Expect(template).To(Equal(mockTemplate))
			}
		})

		It("Should cache each template separately", func() {
			mockGet(mockTemplate.Id).Times(1)
			mockGet("other-id").Times(1)

			_, _ = apiClient.CachedTemplate(mockTemplate.Id)
			_, _ = apiClient.CachedTemplate("other-id")
			_, _ = apiClient.CachedTemplate(mockTemplate.Id)
			_, _ = apiClient.CachedTemplate("other-id")
		})

		It("Should send one GET request for concurrent reads", func() {
			mockGet(mockTemplate.Id).Times(1)

			var wg sync.WaitGroup

			for range 20 {
				wg.Go(func() {
					defer GinkgoRecover()

					template, err := apiClient.CachedTemplate(mockTemplate.Id)
					Expect(err).To(BeNil())
					Expect(template).To(Equal(mockTemplate))
				})
			}

			wg.Wait()
		})

		It("Should not cache an error", func() {
			gomock.InOrder(
				mockHttpClient.EXPECT().Get("/blueprints/"+mockTemplate.Id, gomock.Nil(), gomock.Any()).
					Times(1).Return(errors.New("error")),
				mockGet(mockTemplate.Id).Times(1),
			)

			_, err := apiClient.CachedTemplate(mockTemplate.Id)
			Expect(err).To(MatchError("error"))

			template, err := apiClient.CachedTemplate(mockTemplate.Id)
			Expect(err).To(BeNil())
			Expect(template).To(Equal(mockTemplate))
		})

		DescribeTable("Should send a new GET request after the template changes",
			func(change func()) {
				mockGet(mockTemplate.Id).Times(2)
				mockGet("other-id").Times(1)

				_, _ = apiClient.CachedTemplate(mockTemplate.Id)
				_, _ = apiClient.CachedTemplate("other-id")

				change()

				_, _ = apiClient.CachedTemplate(mockTemplate.Id)
				// Changing one template must not drop another template's entry.
				_, _ = apiClient.CachedTemplate("other-id")
			},
			Entry("TemplateUpdate", func() {
				mockOrganizationIdCall().Times(1)
				mockHttpClient.EXPECT().Put("/blueprints/"+mockTemplate.Id, gomock.Any(), gomock.Any()).Times(1)

				_, _ = apiClient.TemplateUpdate(mockTemplate.Id, TemplateCreatePayload{})
			}),
			Entry("TemplateDelete", func() {
				mockHttpClient.EXPECT().Delete("/blueprints/"+mockTemplate.Id, nil).Times(1)

				_ = apiClient.TemplateDelete(mockTemplate.Id)
			}),
			Entry("AssignTemplateToProject", func() {
				mockHttpClient.EXPECT().Patch("/blueprints/"+mockTemplate.Id+"/projects", gomock.Any(), gomock.Any()).Times(1)

				_, _ = apiClient.AssignTemplateToProject(mockTemplate.Id, TemplateAssignmentToProjectPayload{ProjectId: "project-id"})
			}),
			Entry("RemoveTemplateFromProject", func() {
				mockHttpClient.EXPECT().Delete("/blueprints/"+mockTemplate.Id+"/projects/project-id", nil).Times(1)

				_ = apiClient.RemoveTemplateFromProject(mockTemplate.Id, "project-id")
			}),
			Entry("a failed RemoveTemplateFromProject", func() {
				// The request may have reached the API before failing, so the entry is dropped anyway.
				mockHttpClient.EXPECT().Delete("/blueprints/"+mockTemplate.Id+"/projects/project-id", nil).
					Times(1).Return(errors.New("error"))

				_ = apiClient.RemoveTemplateFromProject(mockTemplate.Id, "project-id")
			}),
		)

		It("Should not store a GET that was in flight when the template changed", func() {
			started := make(chan struct{})
			release := make(chan struct{})

			gomock.InOrder(
				mockHttpClient.EXPECT().Get("/blueprints/"+mockTemplate.Id, gomock.Nil(), gomock.Any()).
					Times(1).
					Do(func(path string, request any, response *Template) {
						close(started)
						<-release

						*response = mockTemplate
					}),
				mockGet(mockTemplate.Id).Times(1),
			)
			mockHttpClient.EXPECT().Delete("/blueprints/"+mockTemplate.Id+"/projects/project-id", nil).Times(1)

			done := make(chan struct{})

			go func() {
				defer GinkgoRecover()
				defer close(done)

				_, _ = apiClient.CachedTemplate(mockTemplate.Id)
			}()

			<-started

			_ = apiClient.RemoveTemplateFromProject(mockTemplate.Id, "project-id")

			close(release)
			<-done

			_, _ = apiClient.CachedTemplate(mockTemplate.Id)
		})
	})

	Describe("Templates", func() {
		var returnedTemplates []Template

		mockTemplates := []Template{mockTemplate}

		BeforeEach(func() {
			mockOrganizationIdCall()

			expectedPayload := map[string]string{"organizationId": organizationId}
			httpCall = mockHttpClient.EXPECT().
				Get("/blueprints", expectedPayload, gomock.Any()).
				Do(func(path string, request any, response *[]Template) {
					*response = mockTemplates
				})
			returnedTemplates, _ = apiClient.Templates()
		})

		It("Should get organization id", func() {
			organizationIdCall.Times(1)
		})

		It("Should send GET request", func() {
			httpCall.Times(1)
		})

		It("Should return template", func() {
			Expect(returnedTemplates).To(Equal(mockTemplates))
		})
	})

	Describe("TemplatesByName", func() {
		var returnedTemplates []Template

		mockTemplates := []Template{mockTemplate}

		BeforeEach(func() {
			mockOrganizationIdCall()

			expectedPayload := map[string]string{"organizationId": organizationId, "name": mockTemplate.Name}
			httpCall = mockHttpClient.EXPECT().
				Get("/blueprints", expectedPayload, gomock.Any()).
				Do(func(path string, request any, response *[]Template) {
					*response = mockTemplates
				})
			returnedTemplates, _ = apiClient.TemplatesByName(mockTemplate.Name)
		})

		It("Should get organization id", func() {
			organizationIdCall.Times(1)
		})

		It("Should send GET request with name filter", func() {
			httpCall.Times(1)
		})

		It("Should return template", func() {
			Expect(returnedTemplates).To(Equal(mockTemplates))
		})
	})

	Describe("TemplatesByTags", func() {
		var returnedTemplates []Template

		mockTemplates := []Template{mockTemplate}

		BeforeEach(func() {
			mockOrganizationIdCall()

			expectedPayload := map[string]string{"organizationId": organizationId, "tags": "owner,team=eng"}
			httpCall = mockHttpClient.EXPECT().
				Get("/blueprints", expectedPayload, gomock.Any()).
				Do(func(path string, request any, response *[]Template) {
					*response = mockTemplates
				})
			returnedTemplates, _ = apiClient.TemplatesByTags([]string{"owner", "team=eng"})
		})

		It("Should get organization id", func() {
			organizationIdCall.Times(1)
		})

		It("Should send GET request with the tag filters joined by a comma", func() {
			httpCall.Times(1)
		})

		It("Should return templates", func() {
			Expect(returnedTemplates).To(Equal(mockTemplates))
		})
	})

	Describe("TemplateCreate", func() {
		var (
			createdTemplate Template
			err             error
		)

		BeforeEach(func() {
			mockOrganizationIdCall()

			createTemplatePayload := TemplateCreatePayload{}
			_ = copier.Copy(&createTemplatePayload, &mockTemplate)

			expectedCreateRequest := createTemplatePayload
			expectedCreateRequest.OrganizationId = organizationId

			httpCall = mockHttpClient.EXPECT().
				Post("/blueprints", expectedCreateRequest, gomock.Any()).
				Do(func(path string, request any, response *Template) {
					*response = mockTemplate
				})

			createdTemplate, err = apiClient.TemplateCreate(createTemplatePayload)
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

		It("Should return created configuration variable", func() {
			Expect(createdTemplate).To(Equal(mockTemplate))
		})
	})

	Describe("TemplateDelete", func() {
		var err error

		BeforeEach(func() {
			httpCall = mockHttpClient.EXPECT().Delete("/blueprints/"+mockTemplate.Id, nil).Times(1)
			err = apiClient.TemplateDelete(mockTemplate.Id)
		})

		It("should not return an error", func() {
			Expect(err).To(BeNil())
		})
	})

	Describe("TemplateUpdate", func() {
		var (
			updatedTemplate Template
			err             error
		)

		BeforeEach(func() {
			mockOrganizationIdCall()

			updateTemplatePayload := TemplateCreatePayload{}
			_ = copier.Copy(&updateTemplatePayload, &mockTemplate)

			expectedUpdateRequest := updateTemplatePayload
			expectedUpdateRequest.OrganizationId = organizationId

			httpCall = mockHttpClient.EXPECT().
				Put("/blueprints/"+mockTemplate.Id, expectedUpdateRequest, gomock.Any()).
				Do(func(path string, request any, response *Template) {
					*response = mockTemplate
				})

			updatedTemplate, err = apiClient.TemplateUpdate(mockTemplate.Id, updateTemplatePayload)
		})

		It("Should send POST request with expected payload", func() {
			httpCall.Times(1)
		})

		It("Should not return an error", func() {
			Expect(err).To(BeNil())
		})

		It("Should return configuration value received from API", func() {
			Expect(updatedTemplate).To(Equal(mockTemplate))
		})
	})

	Describe("add template to project", func() {
		templateAssignmentToProjectPayload := TemplateAssignmentToProjectPayload{
			ProjectId: "project-id",
		}

		var (
			assignedTemplate Template
			err              error
		)

		BeforeEach(func() {
			expectedAssignRequest := templateAssignmentToProjectPayload

			httpCall = mockHttpClient.EXPECT().
				Patch("/blueprints/"+mockTemplate.Id+"/projects", expectedAssignRequest, gomock.Any()).
				Do(func(path string, request any, response *Template) {
					*response = mockTemplate
				})

			assignedTemplate, err = apiClient.AssignTemplateToProject(mockTemplate.Id, templateAssignmentToProjectPayload)
		})

		It("Should send POST request with expected payload", func() {
			httpCall.Times(1)
		})

		It("Should not return an error", func() {
			Expect(err).To(BeNil())
		})

		It("Should return template from API", func() {
			Expect(assignedTemplate).To(Equal(mockTemplate))
		})
		It("should return an error on empty projectId", func() {
			assignedTemplate, err = apiClient.AssignTemplateToProject(mockTemplate.Id, TemplateAssignmentToProjectPayload{})
			Expect(err).To(BeEquivalentTo(errors.New("must specify projectId on assignment to a template")))
		})
	})

	Describe("remove template from project", func() {
		var err error

		projectId := "project-id"

		BeforeEach(func() {
			httpCall = mockHttpClient.EXPECT().Delete("/blueprints/"+mockTemplate.Id+"/projects/"+projectId, nil).Times(1)
			err = apiClient.RemoveTemplateFromProject(mockTemplate.Id, projectId)
		})

		It("should not return an error", func() {
			Expect(err).To(BeNil())
		})
	})

	Describe("VariablesFromRepository", func() {
		var (
			returnedVariables []ConfigurationVariable
			err               error
		)

		payload := &VariablesFromRepositoryPayload{
			GithubInstallationId: 1111,
			Path:                 "path",
			Revision:             "1",
			Repository:           "main",
			SshKeyIds: []string{
				"1", "2",
			},
		}

		expectedParams := map[string]string{
			"githubInstallationId": strconv.Itoa(payload.GithubInstallationId),
			"path":                 payload.Path,
			"revision":             payload.Revision,
			"repository":           payload.Repository,
			"sshKeyIds":            `["1","2"]`,
			"organizationId":       organizationId,
		}

		BeforeEach(func() {
			mockOrganizationIdCall()

			httpCall = mockHttpClient.EXPECT().
				Get("/blueprints/variables-from-repository", expectedParams, gomock.Any()).
				Do(func(path string, request any, response *[]ConfigurationVariable) {
					*response = []ConfigurationVariable{}
				})
			returnedVariables, err = apiClient.VariablesFromRepository(payload)
		})

		It("Should return variables", func() {
			Expect(err).To(BeNil())
			Expect(returnedVariables).To(Equal([]ConfigurationVariable{}))
		})
	})
})
