package env0

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"go.uber.org/mock/gomock"
)

func TestUnitVariableSetResource(t *testing.T) {
	t.Parallel()

	resourceType := "env0_variable_set"
	resourceName := "test"
	accessor := resourceAccessor(resourceType, resourceName)

	organizationId := "org"
	projectId := "proj"

	configurationSet := client.ConfigurationSet{
		Id:          "idddd111",
		Name:        "name1",
		Description: "des1",
	}

	textVariable := client.ConfigurationVariable{
		Name:           "nv1",
		Value:          "v1",
		OrganizationId: organizationId,
		IsSensitive:    new(false),
		IsReadOnly:     new(false),
		Scope:          "SET",
		Type:           (*client.ConfigurationVariableType)(new(1)),
		Schema: &client.ConfigurationVariableSchema{
			Type: "string",
		},
	}

	textVariableWithScopeId := textVariable
	textVariableWithScopeId.Id = "idtextvariable"
	textVariableWithScopeId.ScopeId = configurationSet.Id

	sensitiveTextVariable := client.ConfigurationVariable{
		Name:           "nv1",
		Value:          "v2",
		OrganizationId: organizationId,
		IsSensitive:    new(true),
		IsReadOnly:     new(false),
		Scope:          "SET",
		Type:           (*client.ConfigurationVariableType)(new(0)),
		Schema: &client.ConfigurationVariableSchema{
			Type: "string",
		},
	}

	sensitiveTextVariableWithScopeId := sensitiveTextVariable
	sensitiveTextVariableWithScopeId.Id = "idsentivetextvariable"
	sensitiveTextVariableWithScopeId.ScopeId = configurationSet.Id
	sensitiveTextVariableWithScopeId.Value = "OMITTED"

	hclVariable := client.ConfigurationVariable{
		Name:           "hcl1",
		Value:          "sdzdfsdfsd",
		OrganizationId: organizationId,
		IsSensitive:    new(false),
		IsReadOnly:     new(false),
		Scope:          "SET",
		Type:           (*client.ConfigurationVariableType)(new(1)),
		Schema: &client.ConfigurationVariableSchema{
			Format: "HCL",
		},
	}

	hclVariableWithScopeId := hclVariable
	hclVariableWithScopeId.Id = "idhclvariable"
	hclVariableWithScopeId.ScopeId = configurationSet.Id

	jsonVariable := client.ConfigurationVariable{
		Name:           "json1",
		Value:          "{}",
		OrganizationId: organizationId,
		IsSensitive:    new(false),
		IsReadOnly:     new(false),
		Scope:          "SET",
		Type:           (*client.ConfigurationVariableType)(new(1)),
		Schema: &client.ConfigurationVariableSchema{
			Format: "JSON",
		},
	}

	jsonVariableWithScopeId := jsonVariable
	jsonVariableWithScopeId.Id = "idjsonvariable"
	jsonVariableWithScopeId.ScopeId = configurationSet.Id

	dropdownVariable := client.ConfigurationVariable{
		Name:           "dropdown123",
		Value:          "o1",
		OrganizationId: organizationId,
		IsSensitive:    new(false),
		IsReadOnly:     new(false),
		Scope:          "SET",
		Type:           (*client.ConfigurationVariableType)(new(1)),
		Schema: &client.ConfigurationVariableSchema{
			Type: "string",
			Enum: []string{
				"o1", "o2",
			},
		},
	}

	dropdownVariableWithScopeId := dropdownVariable
	dropdownVariableWithScopeId.Id = "iddropdownvariable"
	dropdownVariableWithScopeId.ScopeId = configurationSet.Id

	readOnlyVariable := client.ConfigurationVariable{
		Name:           "ro1",
		Value:          "rov1",
		OrganizationId: organizationId,
		IsSensitive:    new(false),
		IsReadOnly:     new(true),
		Scope:          "SET",
		Type:           (*client.ConfigurationVariableType)(new(1)),
		Schema: &client.ConfigurationVariableSchema{
			Type: "string",
		},
	}

	readOnlyVariableWithScopeId := readOnlyVariable
	readOnlyVariableWithScopeId.Id = "idreadonlyvariable"
	readOnlyVariableWithScopeId.ScopeId = configurationSet.Id

	t.Run("basic - organization scope", func(t *testing.T) {
		createPayload := client.CreateConfigurationSetPayload{
			Name:        configurationSet.Name,
			Description: configurationSet.Description,
			Scope:       "organization",
			ConfigurationProperties: []client.ConfigurationVariable{
				textVariable,
				sensitiveTextVariable,
				hclVariable,
				jsonVariable,
				dropdownVariable,
				readOnlyVariable,
			},
		}

		createTestCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: fmt.Sprintf(`
					resource "%s" "%s" {
						name = "%s"
						description = "%s"

						variable {
							name = "%s"
							value = "%s"
							type = "terraform"
							format = "text"
						}

						variable {
							name = "%s"
							value = "%s"
							format = "text"
							is_sensitive = true
						}

						variable {
							name = "%s"
							value = "%s"
							type = "terraform"
							format = "hcl"
						}

						variable {
							name = "%s"
							value = "%s"
							type = "terraform"
							format = "json"
						}

						variable {
							name = "%s"
							dropdown_values = ["o1", "o2"]
							type = "terraform"
							format = "dropdown"
						}

						variable {
							name = "%s"
							value = "%s"
							type = "terraform"
							format = "text"
							is_read_only = true
						}
					}`, resourceType, resourceName, createPayload.Name, createPayload.Description,
						textVariable.Name, textVariable.Value,
						sensitiveTextVariable.Name, sensitiveTextVariable.Value,
						hclVariable.Name, hclVariable.Value,
						jsonVariable.Name, jsonVariable.Value,
						dropdownVariable.Name,
						readOnlyVariable.Name, readOnlyVariable.Value,
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", configurationSet.Id),
						resource.TestCheckResourceAttr(accessor, "name", configurationSet.Name),
						resource.TestCheckResourceAttr(accessor, "description", configurationSet.Description),
						resource.TestCheckResourceAttr(accessor, "scope", "organization"),
						resource.TestCheckResourceAttr(accessor, "variable.0.value", textVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.0.name", textVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.0.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "text"),
						resource.TestCheckResourceAttr(accessor, "variable.1.value", sensitiveTextVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.1.name", sensitiveTextVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.1.type", "environment"),
						resource.TestCheckResourceAttr(accessor, "variable.1.format", "text"),
						resource.TestCheckResourceAttr(accessor, "variable.1.is_sensitive", "true"),
						resource.TestCheckResourceAttr(accessor, "variable.2.value", hclVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.2.name", hclVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.2.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.2.format", "hcl"),
						resource.TestCheckResourceAttr(accessor, "variable.3.value", jsonVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.3.name", jsonVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.3.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.3.format", "json"),
						resource.TestCheckResourceAttr(accessor, "variable.4.dropdown_values.0", dropdownVariable.Schema.Enum[0]),
						resource.TestCheckResourceAttr(accessor, "variable.4.dropdown_values.1", dropdownVariable.Schema.Enum[1]),
						resource.TestCheckResourceAttr(accessor, "variable.4.name", dropdownVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.4.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.4.format", "dropdown"),
						resource.TestCheckResourceAttr(accessor, "variable.0.is_read_only", "false"),
						resource.TestCheckResourceAttr(accessor, "variable.5.value", readOnlyVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.5.name", readOnlyVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.5.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.5.format", "text"),
						resource.TestCheckResourceAttr(accessor, "variable.5.is_read_only", "true"),
					),
				},
			},
		}

		runUnitTest(t, createTestCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationId().AnyTimes().Return(organizationId, nil)

			gomock.InOrder(
				mock.EXPECT().ConfigurationSetCreate(&createPayload).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationSet(configurationSet.Id).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(1).Return([]client.ConfigurationVariable{
					textVariableWithScopeId,
					sensitiveTextVariableWithScopeId,
					hclVariableWithScopeId,
					jsonVariableWithScopeId,
					dropdownVariableWithScopeId,
					readOnlyVariableWithScopeId,
				}, nil),
				mock.EXPECT().ConfigurationSetDelete(configurationSet.Id).Times(1).Return(nil),
			)
		})
	})

	t.Run("basic - project scope", func(t *testing.T) {
		createPayload := client.CreateConfigurationSetPayload{
			Name:        configurationSet.Name,
			Description: configurationSet.Description,
			Scope:       "project",
			ScopeId:     projectId,
			ConfigurationProperties: []client.ConfigurationVariable{
				textVariable,
			},
		}

		createTestCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: fmt.Sprintf(`
					resource "%s" "%s" {
						name = "%s"
						description = "%s"
						scope = "project"
						scope_id = "%s"

						variable {
							name = "%s"
							value = "%s"
							type = "terraform"
							format = "text"
						}
					}`, resourceType, resourceName, createPayload.Name, createPayload.Description, createPayload.ScopeId,
						textVariable.Name, textVariable.Value,
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", configurationSet.Id),
						resource.TestCheckResourceAttr(accessor, "name", configurationSet.Name),
						resource.TestCheckResourceAttr(accessor, "description", configurationSet.Description),
						resource.TestCheckResourceAttr(accessor, "scope", "project"),
						resource.TestCheckResourceAttr(accessor, "scope_id", projectId),
						resource.TestCheckResourceAttr(accessor, "variable.0.value", textVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.0.name", textVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.0.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "text"),
					),
				},
			},
		}

		runUnitTest(t, createTestCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationId().AnyTimes().Return(organizationId, nil)

			gomock.InOrder(
				mock.EXPECT().ConfigurationSetCreate(&createPayload).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationSet(configurationSet.Id).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(1).Return([]client.ConfigurationVariable{
					textVariableWithScopeId,
				}, nil),
				mock.EXPECT().ConfigurationSetDelete(configurationSet.Id).Times(1).Return(nil),
			)
		})
	})

	t.Run("update", func(t *testing.T) {
		createPayload := client.CreateConfigurationSetPayload{
			Name:        configurationSet.Name,
			Description: configurationSet.Description,
			Scope:       "organization",
			ConfigurationProperties: []client.ConfigurationVariable{
				textVariable,
			},
		}

		updatedTextVariable := textVariable
		updatedTextVariable.Value = "new-value"

		updatedTextVariableWithScopeId := textVariableWithScopeId
		updatedTextVariableWithScopeId.Value = updatedTextVariable.Value

		updatedDropDownVariable := dropdownVariable
		updatedDropDownVariable.Name = updatedTextVariable.Name
		updatedDropDownVariable.Id = ""
		updatedDropDownVariable.ScopeId = configurationSet.Id

		updatedDropDownVariableRes := dropdownVariableWithScopeId
		updatedDropDownVariableRes.Name = updatedDropDownVariable.Name

		dropdownVariable2 := updatedDropDownVariableRes
		dropdownVariable2.Value = "o3"
		schema := *dropdownVariable2.Schema
		dropdownVariable2.Schema = &schema
		dropdownVariable2.Schema.Enum = []string{"o3", "o2"}

		deleteDropdownVariable2 := dropdownVariable2
		deleteDropdownVariable2.ToDelete = new(true)

		updateTestCase := resource.TestCase{
			// Create a text variable.
			Steps: []resource.TestStep{
				{
					Config: fmt.Sprintf(`
					resource "%s" "%s" {
						name = "%s"
						description = "%s"

						variable {
							name = "%s"
							value = "%s"
							type = "terraform"
							format = "text"
						}
					}`, resourceType, resourceName, configurationSet.Name, configurationSet.Description,
						textVariable.Name, textVariable.Value,
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", configurationSet.Id),
						resource.TestCheckResourceAttr(accessor, "name", configurationSet.Name),
						resource.TestCheckResourceAttr(accessor, "description", configurationSet.Description),
						resource.TestCheckResourceAttr(accessor, "scope", "organization"),
						resource.TestCheckResourceAttr(accessor, "variable.0.value", textVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.0.name", textVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.0.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "text"),
					),
				},
				// Update the value of a text variable.
				{
					Config: fmt.Sprintf(`
					resource "%s" "%s" {
						name = "%s"
						description = "%s"

						variable {
							name = "%s"
							value = "%s"
							type = "terraform"
							format = "text"
						}
					}`, resourceType, resourceName, configurationSet.Name, configurationSet.Description,
						updatedTextVariable.Name, updatedTextVariable.Value,
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", configurationSet.Id),
						resource.TestCheckResourceAttr(accessor, "name", configurationSet.Name),
						resource.TestCheckResourceAttr(accessor, "description", configurationSet.Description),
						resource.TestCheckResourceAttr(accessor, "scope", "organization"),
						resource.TestCheckResourceAttr(accessor, "variable.0.value", updatedTextVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.0.name", textVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.0.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "text"),
					),
				},
				// Switch the variable format - will update without an id.
				{
					Config: fmt.Sprintf(`
					resource "%s" "%s" {
						name = "%s"
						description = "%s"

						variable {
							name = "%s"
							dropdown_values = ["o1", "o2"]
							type = "terraform"
							format = "dropdown"
						}
					}`, resourceType, resourceName, configurationSet.Name, configurationSet.Description,
						updatedDropDownVariable.Name,
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", configurationSet.Id),
						resource.TestCheckResourceAttr(accessor, "name", configurationSet.Name),
						resource.TestCheckResourceAttr(accessor, "description", configurationSet.Description),
						resource.TestCheckResourceAttr(accessor, "scope", "organization"),
						resource.TestCheckResourceAttr(accessor, "variable.0.dropdown_values.0", dropdownVariable.Schema.Enum[0]),
						resource.TestCheckResourceAttr(accessor, "variable.0.dropdown_values.1", dropdownVariable.Schema.Enum[1]),
						resource.TestCheckResourceAttr(accessor, "variable.0.name", textVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.0.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "dropdown"),
					),
				},
				// Update the dropdown values.
				{
					Config: fmt.Sprintf(`
					resource "%s" "%s" {
						name = "%s"
						description = "%s"

						variable {
							name = "%s"
							dropdown_values = ["o3", "o2"]
							type = "terraform"
							format = "dropdown"
						}
					}`, resourceType, resourceName, configurationSet.Name, configurationSet.Description,
						textVariable.Name,
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", configurationSet.Id),
						resource.TestCheckResourceAttr(accessor, "name", configurationSet.Name),
						resource.TestCheckResourceAttr(accessor, "description", configurationSet.Description),
						resource.TestCheckResourceAttr(accessor, "scope", "organization"),
						resource.TestCheckResourceAttr(accessor, "variable.0.dropdown_values.0", dropdownVariable2.Schema.Enum[0]),
						resource.TestCheckResourceAttr(accessor, "variable.0.dropdown_values.1", dropdownVariable2.Schema.Enum[1]),
						resource.TestCheckResourceAttr(accessor, "variable.0.name", textVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.0.type", "terraform"),
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "dropdown"),
					),
				},
				// remove variable.
				{
					Config: fmt.Sprintf(`
						resource "%s" "%s" {
							name = "%s"
							description = "%s"
						}`, resourceType, resourceName, configurationSet.Name, configurationSet.Description,
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", configurationSet.Id),
						resource.TestCheckResourceAttr(accessor, "name", configurationSet.Name),
						resource.TestCheckResourceAttr(accessor, "description", configurationSet.Description),
						resource.TestCheckResourceAttr(accessor, "scope", "organization"),
					),
				},
			},
		}

		runUnitTest(t, updateTestCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationId().AnyTimes().Return(organizationId, nil)
			mock.EXPECT().ConfigurationSet(configurationSet.Id).AnyTimes().Return(&configurationSet, nil)

			gomock.InOrder(
				mock.EXPECT().ConfigurationSetCreate(&createPayload).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(3).Return([]client.ConfigurationVariable{
					textVariableWithScopeId,
				}, nil),
				mock.EXPECT().ConfigurationSetUpdate(configurationSet.Id, &client.UpdateConfigurationSetPayload{
					Name:                           configurationSet.Name,
					Description:                    configurationSet.Description,
					ConfigurationPropertiesChanges: []client.ConfigurationVariable{updatedTextVariableWithScopeId},
				}).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(3).Return([]client.ConfigurationVariable{
					updatedTextVariableWithScopeId,
				}, nil),
				mock.EXPECT().ConfigurationSetUpdate(configurationSet.Id, &client.UpdateConfigurationSetPayload{
					Name:                           configurationSet.Name,
					Description:                    configurationSet.Description,
					ConfigurationPropertiesChanges: []client.ConfigurationVariable{updatedDropDownVariable},
				}).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(3).Return([]client.ConfigurationVariable{
					updatedDropDownVariableRes,
				}, nil),
				mock.EXPECT().ConfigurationSetUpdate(configurationSet.Id, &client.UpdateConfigurationSetPayload{
					Name:                           configurationSet.Name,
					Description:                    configurationSet.Description,
					ConfigurationPropertiesChanges: []client.ConfigurationVariable{dropdownVariable2},
				}).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(3).Return([]client.ConfigurationVariable{
					dropdownVariable2,
				}, nil),
				mock.EXPECT().ConfigurationSetUpdate(configurationSet.Id, &client.UpdateConfigurationSetPayload{
					Name:                           configurationSet.Name,
					Description:                    configurationSet.Description,
					ConfigurationPropertiesChanges: []client.ConfigurationVariable{deleteDropdownVariable2},
				}).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(1).Return([]client.ConfigurationVariable{}, nil),
				mock.EXPECT().ConfigurationSetDelete(configurationSet.Id).Times(1).Return(nil),
			)
		})
	})

	t.Run("update sensitive variable", func(t *testing.T) {
		createPayload := client.CreateConfigurationSetPayload{
			Name:        configurationSet.Name,
			Description: configurationSet.Description,
			Scope:       "organization",
			ConfigurationProperties: []client.ConfigurationVariable{
				sensitiveTextVariable,
			},
		}

		updatedSensitiveTextVariable := sensitiveTextVariableWithScopeId
		updatedSensitiveTextVariable.Value = "some new value 1234 sensitive"

		updateTestCase := resource.TestCase{
			// Create a text variable.
			Steps: []resource.TestStep{
				{
					Config: fmt.Sprintf(`
					resource "%s" "%s" {
						name = "%s"
						description = "%s"

						variable {
							name = "%s"
							value = "%s"
							type = "environment"
							format = "text"
							is_sensitive = true
						}
					}`, resourceType, resourceName, configurationSet.Name, configurationSet.Description,
						sensitiveTextVariable.Name, sensitiveTextVariable.Value,
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", configurationSet.Id),
						resource.TestCheckResourceAttr(accessor, "name", configurationSet.Name),
						resource.TestCheckResourceAttr(accessor, "description", configurationSet.Description),
						resource.TestCheckResourceAttr(accessor, "scope", "organization"),
						resource.TestCheckResourceAttr(accessor, "variable.0.value", sensitiveTextVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.0.name", sensitiveTextVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.0.type", "environment"),
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "text"),
						resource.TestCheckResourceAttr(accessor, "variable.0.is_sensitive", "true"),
					),
				},
				{
					Config: fmt.Sprintf(`
					resource "%s" "%s" {
						name = "%s"
						description = "%s"

						variable {
							name = "%s"
							value = "%s"
							type = "environment"
							format = "text"
							is_sensitive = true
						}
					}`, resourceType, resourceName, configurationSet.Name, configurationSet.Description,
						sensitiveTextVariable.Name, updatedSensitiveTextVariable.Value,
					),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "id", configurationSet.Id),
						resource.TestCheckResourceAttr(accessor, "name", configurationSet.Name),
						resource.TestCheckResourceAttr(accessor, "description", configurationSet.Description),
						resource.TestCheckResourceAttr(accessor, "scope", "organization"),
						resource.TestCheckResourceAttr(accessor, "variable.0.value", updatedSensitiveTextVariable.Value),
						resource.TestCheckResourceAttr(accessor, "variable.0.name", sensitiveTextVariable.Name),
						resource.TestCheckResourceAttr(accessor, "variable.0.type", "environment"),
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "text"),
						resource.TestCheckResourceAttr(accessor, "variable.0.is_sensitive", "true"),
					),
				},
			},
		}

		runUnitTest(t, updateTestCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationId().AnyTimes().Return(organizationId, nil)
			mock.EXPECT().ConfigurationSet(configurationSet.Id).AnyTimes().Return(&configurationSet, nil)

			gomock.InOrder(
				mock.EXPECT().ConfigurationSetCreate(&createPayload).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(3).Return([]client.ConfigurationVariable{
					sensitiveTextVariableWithScopeId,
				}, nil),
				mock.EXPECT().ConfigurationSetUpdate(configurationSet.Id, &client.UpdateConfigurationSetPayload{
					Name:                           configurationSet.Name,
					Description:                    configurationSet.Description,
					ConfigurationPropertiesChanges: []client.ConfigurationVariable{updatedSensitiveTextVariable},
				}).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(1).Return([]client.ConfigurationVariable{
					sensitiveTextVariableWithScopeId,
				}, nil),
				mock.EXPECT().ConfigurationSetDelete(configurationSet.Id).Times(1).Return(nil),
			)
		})
	})

	t.Run("multi select", func(t *testing.T) {
		multiSelectVariable := client.ConfigurationVariable{
			Name:           "multi1",
			Value:          `["a","b"]`,
			OrganizationId: organizationId,
			IsSensitive:    new(false),
			IsReadOnly:     new(false),
			Scope:          "SET",
			Type:           (*client.ConfigurationVariableType)(new(1)),
			Schema: &client.ConfigurationVariableSchema{
				Type: "array",
				Enum: []string{"a", "b", "c"},
			},
		}

		multiSelectVariableWithScopeId := multiSelectVariable
		multiSelectVariableWithScopeId.Id = "idmultiselectvariable"
		multiSelectVariableWithScopeId.ScopeId = configurationSet.Id

		emptyMultiSelectVariable := multiSelectVariableWithScopeId
		emptyMultiSelectVariable.Value = "[]"

		dropdownFromMultiSelect := dropdownVariable
		dropdownFromMultiSelect.Name = multiSelectVariable.Name
		dropdownFromMultiSelect.ScopeId = configurationSet.Id
		dropdownFromMultiSelect.Value = "a"
		dropdownFromMultiSelect.Schema = &client.ConfigurationVariableSchema{
			Type: "string",
			Enum: []string{"a", "b", "c"},
		}

		dropdownFromMultiSelectRes := dropdownFromMultiSelect
		dropdownFromMultiSelectRes.Id = multiSelectVariableWithScopeId.Id

		dropdownFromMultiSelect.Id = ""

		variableConfig := func(variableBody string) string {
			return fmt.Sprintf(`
			resource "%s" "%s" {
				name = "%s"
				description = "%s"

				variable {
					name = "%s"
					type = "terraform"
					dropdown_values = ["a", "b", "c"]
					%s
				}
			}`, resourceType, resourceName, configurationSet.Name, configurationSet.Description, multiSelectVariable.Name, variableBody)
		}

		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: variableConfig(`format = "multi_select"
					values = ["a", "b"]`),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "multi_select"),
						resource.TestCheckResourceAttr(accessor, "variable.0.dropdown_values.#", "3"),
						resource.TestCheckResourceAttr(accessor, "variable.0.values.#", "2"),
						resource.TestCheckResourceAttr(accessor, "variable.0.values.0", "a"),
						resource.TestCheckResourceAttr(accessor, "variable.0.values.1", "b"),
					),
				},
				{
					Config: variableConfig(`format = "multi_select"
					values = []`),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "multi_select"),
						resource.TestCheckResourceAttr(accessor, "variable.0.values.#", "0"),
					),
				},
				{
					Config: variableConfig(`format = "dropdown"`),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "variable.0.format", "dropdown"),
						resource.TestCheckResourceAttr(accessor, "variable.0.values.#", "0"),
					),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().OrganizationId().AnyTimes().Return(organizationId, nil)
			mock.EXPECT().ConfigurationSet(configurationSet.Id).AnyTimes().Return(&configurationSet, nil)

			gomock.InOrder(
				mock.EXPECT().ConfigurationSetCreate(&client.CreateConfigurationSetPayload{
					Name:                    configurationSet.Name,
					Description:             configurationSet.Description,
					Scope:                   "organization",
					ConfigurationProperties: []client.ConfigurationVariable{multiSelectVariable},
				}).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(3).Return([]client.ConfigurationVariable{multiSelectVariableWithScopeId}, nil),
				mock.EXPECT().ConfigurationSetUpdate(configurationSet.Id, &client.UpdateConfigurationSetPayload{
					Name:                           configurationSet.Name,
					Description:                    configurationSet.Description,
					ConfigurationPropertiesChanges: []client.ConfigurationVariable{emptyMultiSelectVariable},
				}).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(3).Return([]client.ConfigurationVariable{emptyMultiSelectVariable}, nil),
				mock.EXPECT().ConfigurationSetUpdate(configurationSet.Id, &client.UpdateConfigurationSetPayload{
					Name:                           configurationSet.Name,
					Description:                    configurationSet.Description,
					ConfigurationPropertiesChanges: []client.ConfigurationVariable{dropdownFromMultiSelect},
				}).Times(1).Return(&configurationSet, nil),
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(1).Return([]client.ConfigurationVariable{dropdownFromMultiSelectRes}, nil),
				mock.EXPECT().ConfigurationSetDelete(configurationSet.Id).Times(1).Return(nil),
			)
		})

		t.Run("a rejected update does not block the next plan", func(t *testing.T) {
			validConfig := variableConfig(`format = "multi_select"
			values = ["a", "b"]`)

			testCase := resource.TestCase{
				Steps: []resource.TestStep{
					{Config: validConfig},
					{
						Config: variableConfig(`format = "multi_select"
						values = ["z"]`),
						ExpectError: regexp.MustCompile("value - 'z' is not one of the enum options"),
					},
					// Fails to refresh if the rejected values in state are checked.
					{Config: validConfig},
				},
			}

			runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
				mock.EXPECT().OrganizationId().AnyTimes().Return(organizationId, nil)
				mock.EXPECT().ConfigurationSet(configurationSet.Id).AnyTimes().Return(&configurationSet, nil)
				mock.EXPECT().ConfigurationSetCreate(gomock.Any()).Times(1).Return(&configurationSet, nil)
				mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).AnyTimes().Return([]client.ConfigurationVariable{multiSelectVariableWithScopeId}, nil)
				mock.EXPECT().ConfigurationSetUpdate(gomock.Any(), gomock.Any()).Times(0)
				mock.EXPECT().ConfigurationSetDelete(configurationSet.Id).Times(1).Return(nil)
			})
		})

		t.Run("a selection outside the options on the server does not block refresh", func(t *testing.T) {
			outsideOptions := multiSelectVariableWithScopeId
			outsideOptions.Value = `["a","z"]`

			testCase := resource.TestCase{
				Steps: []resource.TestStep{
					{Config: variableConfig(`format = "multi_select"
					values = ["a", "b"]`)},
					{RefreshState: true, ExpectNonEmptyPlan: true},
					{
						RefreshState:       true,
						ExpectNonEmptyPlan: true,
						Check:              resource.TestCheckResourceAttr(accessor, "variable.0.values.1", "z"),
					},
				},
			}

			runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
				mock.EXPECT().OrganizationId().AnyTimes().Return(organizationId, nil)
				mock.EXPECT().ConfigurationSet(configurationSet.Id).AnyTimes().Return(&configurationSet, nil)
				mock.EXPECT().ConfigurationSetCreate(gomock.Any()).Times(1).Return(&configurationSet, nil)
				gomock.InOrder(
					mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).Times(2).Return([]client.ConfigurationVariable{multiSelectVariableWithScopeId}, nil),
					mock.EXPECT().ConfigurationVariablesBySetId(configurationSet.Id).AnyTimes().Return([]client.ConfigurationVariable{outsideOptions}, nil),
				)
				mock.EXPECT().ConfigurationSetDelete(configurationSet.Id).Times(1).Return(nil)
			})
		})
	})

	t.Run("failures", func(t *testing.T) {
		runFailure := func(testName string, config string, errorMessage string) {
			t.Run(testName, func(t *testing.T) {
				testCase := resource.TestCase{
					Steps: []resource.TestStep{
						{
							Config:      config,
							ExpectError: regexp.MustCompile(errorMessage),
						},
					},
				}

				runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
					mock.EXPECT().OrganizationId().AnyTimes().Return(organizationId, nil)
				})
			})
		}

		runFailure("no value - text", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "text"
				}
			}`, resourceType, resourceName), "free text variable 'a' must have a value")

		runFailure("no value - hcl", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "hcl"
				}
			}`, resourceType, resourceName), "hcl variable 'a' must have a value")

		runFailure("no value - json", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "json"
				}
			}`, resourceType, resourceName), "json variable 'a' must have a value")

		runFailure("no dropdown_values", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "dropdown"
				}
			}`, resourceType, resourceName), "dropdown variable 'a' must have dropdown_values")

		runFailure("multi_select without dropdown_values", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "multi_select"
				}
			}`, resourceType, resourceName), "multi_select variable 'a' must have dropdown_values")

		runFailure("multi_select value not in dropdown_values", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "multi_select"
					dropdown_values = ["x", "y"]
					values = ["z"]
				}
			}`, resourceType, resourceName), "value - 'z' is not one of the enum options")

		runFailure("multi_select duplicate values", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "multi_select"
					dropdown_values = ["x", "y"]
					values = ["x", "x"]
				}
			}`, resourceType, resourceName), "value - 'x' is selected more than once")

		runFailure("multi_select with value", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "multi_select"
					dropdown_values = ["x", "y"]
					value = "x"
				}
			}`, resourceType, resourceName), "multi_select variable 'a' cannot have a value, use 'values'")

		runFailure("multi_select sensitive", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "multi_select"
					dropdown_values = ["x", "y"]
					is_sensitive = true
				}
			}`, resourceType, resourceName), "multi_select variable 'a' cannot be sensitive")

		runFailure("values without multi_select", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "dropdown"
					dropdown_values = ["x", "y"]
					values = ["x"]
				}
			}`, resourceType, resourceName), "'values' can only be set for the 'multi_select' format")

		runFailure("invalid json", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "organization"

				variable {
					name = "a"
					type = "terraform"
					format = "json"
					value = "i am not a valid json"
				}
			}`, resourceType, resourceName), "json variable 'a' is not a valid json value")

		runFailure("project scope with no scope id", fmt.Sprintf(`
			resource "%s" "%s" {
				name = "fail"
				description = "description1"
				scope = "project"
			}`, resourceType, resourceName), "scope_id must be configured for the scope 'project'")
	})
}
