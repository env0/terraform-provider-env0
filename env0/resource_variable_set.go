package env0

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const multiSelectFormat = "multi_select"

var variableSetVariableSchema *schema.Resource = &schema.Resource{
	Schema: map[string]*schema.Schema{
		"name": {
			Type:        schema.TypeString,
			Description: "variable name",
			Required:    true,
		},
		"value": {
			Type:        schema.TypeString,
			Description: "variable value for 'hcl', 'json', or 'text' format",
			Optional:    true,
		},
		"dropdown_values": {
			Type:        schema.TypeList,
			Description: "a list of variable values for 'dropdown' and 'multi_select' formats",
			Optional:    true,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
		},
		"values": {
			Type:        schema.TypeList,
			Description: "the selected values for 'multi_select' format. Each must be one of 'dropdown_values'. An empty list selects nothing",
			Optional:    true,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
		},
		"type": {
			Type:             schema.TypeString,
			Description:      "variable type: terraform or environment (defaults to 'environment')",
			Default:          "environment",
			Optional:         true,
			ValidateDiagFunc: NewStringInValidator([]string{"environment", "terraform"}),
		},
		"is_sensitive": {
			Type:        schema.TypeBool,
			Description: "is the value sensitive (defaults to 'false'). Note: 'dropdown' and 'multi_select' value formats cannot be sensitive.",
			Optional:    true,
			Default:     false,
		},
		"is_read_only": {
			Type:        schema.TypeBool,
			Description: "is the variable read-only, i.e. it cannot be overridden in a lower scope (defaults to 'false')",
			Optional:    true,
			Default:     false,
		},
		"format": {
			Type:             schema.TypeString,
			Description:      "the value format: 'text' (free text), 'dropdown' (dropdown list), 'multi_select' (multi select list), 'hcl', 'json'. Note: 'hcl' and 'json' can only be used in terraform variables.",
			Optional:         true,
			Default:          "text",
			ValidateDiagFunc: NewStringInValidator([]string{"text", "dropdown", multiSelectFormat, "hcl", "json"}),
		},
	},
}

func resourceVariableSet() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceVariableSetCreate,
		ReadContext:   resourceVariableSetRead,
		UpdateContext: resourceVariableSetUpdate,
		DeleteContext: resourceVariableSetDelete,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Description: "the name of the variable set",
				Required:    true,
			},
			"description": {
				Type:        schema.TypeString,
				Description: "the description of the variable set",
				Optional:    true,
			},
			"scope": {
				Type:             schema.TypeString,
				Description:      "the scope of the variable set: 'organization', or 'project' (defaults to 'organization')",
				Optional:         true,
				Default:          "organization",
				ValidateDiagFunc: NewStringInValidator([]string{"organization", "project"}),
				ForceNew:         true,
			},
			"scope_id": {
				Type:        schema.TypeString,
				Description: "the scope id (e.g. project id). Note: not required for organization scope.",
				Optional:    true,
				ForceNew:    true,
			},
			"variable": {
				Type:        schema.TypeList,
				Description: "terraform or environment variable",
				Optional:    true,
				Elem:        variableSetVariableSchema,
			},
		},
	}
}

func getVariableFromSchema(d map[string]any, validate bool) (*client.ConfigurationVariable, error) {
	var res client.ConfigurationVariable

	res.Scope = "SET"
	res.Name = d["name"].(string)

	isSensitive, ok := d["is_sensitive"].(bool)
	if !ok {
		isSensitive = false
	}

	res.IsSensitive = &isSensitive

	isReadOnly, ok := d["is_read_only"].(bool)
	if !ok {
		isReadOnly = false
	}

	res.IsReadOnly = &isReadOnly

	variableType := d["type"].(string)
	if variableType == client.TERRAFORM {
		res.Type = (*client.ConfigurationVariableType)(new(1))
	} else {
		res.Type = (*client.ConfigurationVariableType)(new(0))
	}

	value, ok := d["value"].(string)
	if !ok {
		value = ""
	} else {
		res.Value = value
	}

	// Read only needs the name, type and value to match API variables. State holds what the API returned, which may not pass these checks.
	if !validate {
		return &res, nil
	}

	format := d["format"].(string)

	if values, _ := d["values"].([]any); len(values) > 0 && format != multiSelectFormat {
		return nil, fmt.Errorf("variable '%s': 'values' can only be set for the 'multi_select' format", res.Name)
	}

	switch format {
	case "text":
		if len(value) == 0 {
			return nil, fmt.Errorf("free text variable '%s' must have a value", res.Name)
		}

		res.Schema = &client.ConfigurationVariableSchema{
			Type: "string",
		}
	case "hcl":
		if len(value) == 0 {
			return nil, fmt.Errorf("hcl variable '%s' must have a value", res.Name)
		}

		res.Schema = &client.ConfigurationVariableSchema{
			Format: "HCL",
		}
	case "json":
		if len(value) == 0 {
			return nil, fmt.Errorf("json variable '%s' must have a value", res.Name)
		}

		res.Schema = &client.ConfigurationVariableSchema{
			Format: "JSON",
		}

		// validate JSON.
		var js json.RawMessage
		if err := json.Unmarshal([]byte(value), &js); err != nil {
			return nil, fmt.Errorf("json variable '%s' is not a valid json value: %w", res.Name, err)
		}
	case "dropdown":
		ivalues, ok := d["dropdown_values"].([]any)
		if !ok || len(ivalues) == 0 {
			return nil, fmt.Errorf("dropdown variable '%s' must have dropdown_values", res.Name)
		}

		var values []string
		for _, ivalue := range ivalues {
			values = append(values, ivalue.(string))
		}

		res.Value = ivalues[0].(string)
		res.Schema = &client.ConfigurationVariableSchema{
			Type: "string",
			Enum: values,
		}
	case multiSelectFormat:
		if len(value) > 0 {
			return nil, fmt.Errorf("multi_select variable '%s' cannot have a value, use 'values'", res.Name)
		}

		if isSensitive {
			return nil, fmt.Errorf("multi_select variable '%s' cannot be sensitive", res.Name)
		}

		ioptions, _ := d["dropdown_values"].([]any)
		if len(ioptions) == 0 {
			return nil, fmt.Errorf("multi_select variable '%s' must have dropdown_values", res.Name)
		}

		options := toStringSlice(ioptions)

		iselected, _ := d["values"].([]any)

		encoded, err := encodeMultiSelectValue(options, toStringSlice(iselected))
		if err != nil {
			return nil, fmt.Errorf("multi_select variable '%s': %w", res.Name, err)
		}

		res.Value = encoded
		res.Schema = &client.ConfigurationVariableSchema{
			Type: client.MultiSelectSchemaType,
			Enum: options,
		}
	}

	return &res, nil
}

func toStringSlice(values []any) []string {
	res := make([]string, 0, len(values))

	for _, value := range values {
		str, _ := value.(string)
		res = append(res, str)
	}

	return res
}

func getSchemaFromVariables(variables []client.ConfigurationVariable) (any, error) {
	res := make([]any, 0)

	for _, variable := range variables {
		ivariable := make(map[string]any)
		res = append(res, ivariable)

		ivariable["name"] = variable.Name
		if len(variable.Description) > 0 {
			ivariable["description"] = variable.Description
		}

		if variable.Type == nil || *variable.Type == client.ConfigurationVariableTypeEnvironment {
			ivariable["type"] = client.ENVIRONMENT
		} else {
			ivariable["type"] = client.TERRAFORM
		}

		if variable.IsSensitive == nil || !*variable.IsSensitive {
			ivariable["is_sensitive"] = false
		} else {
			ivariable["is_sensitive"] = true
		}

		if variable.IsReadOnly == nil || !*variable.IsReadOnly {
			ivariable["is_read_only"] = false
		} else {
			ivariable["is_read_only"] = true
		}

		switch {
		case variable.Schema.Type == client.MultiSelectSchemaType:
			values, err := parseMultiSelectValue(variable.Value)
			if err != nil {
				return nil, err
			}

			ivariable["format"] = multiSelectFormat
			ivariable["dropdown_values"] = getInterfaceSliceValues(variable.Schema.Enum)
			ivariable["values"] = getInterfaceSliceValues(values)
		case variable.Schema.Type == "string":
			if len(variable.Schema.Enum) > 0 {
				ivariable["format"] = "dropdown"
				ivalues := make([]any, 0)

				for _, value := range variable.Schema.Enum {
					ivalues = append(ivalues, value)
				}

				ivariable["dropdown_values"] = ivalues
			} else {
				ivariable["format"] = "text"
				ivariable["value"] = variable.Value
			}
		case variable.Schema.Format == "HCL":
			ivariable["format"] = "hcl"
			ivariable["value"] = variable.Value
		case variable.Schema.Format == "JSON":
			ivariable["format"] = "json"
			ivariable["value"] = variable.Value
		default:
			return nil, fmt.Errorf("unhandled variable use-case: %s", variable.Name)
		}
	}

	return res, nil
}

func getVariablesFromSchema(d *schema.ResourceData, organizationId string, validate bool) ([]client.ConfigurationVariable, error) {
	res := []client.ConfigurationVariable{}

	ivariables, ok := d.GetOk("variable")
	if !ok {
		return res, nil
	}

	for _, ivariable := range ivariables.([]any) {
		variable, err := getVariableFromSchema(ivariable.(map[string]any), validate)
		if err != nil {
			return nil, err
		}

		variable.OrganizationId = organizationId

		res = append(res, *variable)
	}

	return res, nil
}

func resourceVariableSetCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var err error

	apiClient := meta.(client.ApiClientInterface)

	organizationId, err := apiClient.OrganizationId()
	if err != nil {
		return diag.Errorf("failed to get organization id")
	}

	var payload client.CreateConfigurationSetPayload
	if err := readResourceData(&payload, d); err != nil {
		return diag.Errorf("schema resource data deserialization failed: %v", err)
	}

	if payload.Scope != "organization" && payload.ScopeId == "" {
		return diag.Errorf("scope_id must be configured for the scope '%s'", payload.Scope)
	}

	if payload.ConfigurationProperties, err = getVariablesFromSchema(d, organizationId, true); err != nil {
		return diag.Errorf("failed to get variables from schema: %v", err)
	}

	configurationSet, err := apiClient.ConfigurationSetCreate(&payload)
	if err != nil {
		return diag.Errorf("failed to create a variable set: %v", err)
	}

	d.SetId(configurationSet.Id)

	return nil
}

func resourceVariableSetDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	id := d.Id()

	if err := apiClient.ConfigurationSetDelete(id); err != nil {
		return diag.Errorf("failed to delete a variable set: %v", err)
	}

	return nil
}

type mergedVariables struct {
	currentVariables []client.ConfigurationVariable
	newVariables     []client.ConfigurationVariable
	deletedVariables []client.ConfigurationVariable
}

func mergeVariables(schema []client.ConfigurationVariable, api []client.ConfigurationVariable) *mergedVariables {
	var res mergedVariables

	// To avoid false drifts, keep the order of the 'currentVariables' list similar to the schema as much as possible.
	for _, svariable := range schema {
		found := false

		for _, avariable := range api {
			if svariable.Name == avariable.Name && *svariable.Type == *avariable.Type {
				found = true

				if avariable.IsSensitive != nil && *avariable.IsSensitive {
					// Sensitive - to avoid drift use the value from the schema
					avariable.Value = svariable.Value
				}

				res.currentVariables = append(res.currentVariables, avariable)

				break
			}
		}

		if !found {
			// found a variable in the schema but not in the api - this is a new variable.
			res.newVariables = append(res.newVariables, svariable)
		}
	}

	for _, avariable := range api {
		found := false

		for _, svariable := range schema {
			if svariable.Name == avariable.Name && *svariable.Type == *avariable.Type {
				found = true

				break
			}
		}

		if !found {
			// found a variable in the api but not in the schema - this is a deleted variable.
			res.deletedVariables = append(res.deletedVariables, avariable)
		}
	}

	return &res
}

func resourceVariableSetRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	id := d.Id()

	configurationSet, err := apiClient.ConfigurationSet(id)
	if err != nil {
		return ResourceGetFailure(ctx, "variable_set", d, err)
	}

	if err := writeResourceData(configurationSet, d); err != nil {
		return diag.Errorf("schema resource data serialization failed: %v", err)
	}

	variablesFromApi, err := apiClient.ConfigurationVariablesBySetId(id)
	if err != nil {
		return diag.Errorf("failed to get variables from the variables set: %v", err)
	}

	variablesFromSchema, err := getVariablesFromSchema(d, "", false)
	if err != nil {
		return diag.Errorf("failed to get variables from schema: %v", err)
	}

	mergedVariables := mergeVariables(variablesFromSchema, variablesFromApi)

	// for "READ" the source of truth is the variables from the API - existing + deleted.
	ivariables, err := getSchemaFromVariables(append(mergedVariables.currentVariables, mergedVariables.deletedVariables...))
	if err != nil {
		return diag.Errorf("failed to get schema from variables: %v", err)
	}

	d.Set("variable", ivariables)

	return nil
}

func resourceVariableSetUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var err error

	id := d.Id()

	apiClient := meta.(client.ApiClientInterface)

	organizationId, err := apiClient.OrganizationId()
	if err != nil {
		return diag.Errorf("failed to get organization id")
	}

	var payload client.UpdateConfigurationSetPayload
	if err := readResourceData(&payload, d); err != nil {
		return diag.Errorf("schema resource data deserialization failed: %v", err)
	}

	variablesFromApi, err := apiClient.ConfigurationVariablesBySetId(id)
	if err != nil {
		return diag.Errorf("failed to get variables from the variables set: %v", err)
	}

	variablesFromSchema, err := getVariablesFromSchema(d, organizationId, true)
	if err != nil {
		return diag.Errorf("failed to get variables from schema: %v", err)
	}

	mergedVariables := mergeVariables(variablesFromSchema, variablesFromApi)

	// Any new variables should be added to the delta.
	payload.ConfigurationPropertiesChanges = append(payload.ConfigurationPropertiesChanges, mergedVariables.newVariables...)

	// Any deleted variables should be added to the delta.
	for _, deletedVariable := range mergedVariables.deletedVariables {
		deletedVariable.ToDelete = new(true)
		payload.ConfigurationPropertiesChanges = append(payload.ConfigurationPropertiesChanges, deletedVariable)
	}

	// Check if existing variables have changed. If they have add them to the delta as well.
	for i, svariable := range variablesFromSchema {
		if !d.HasChange(fmt.Sprintf("variable.%d", i)) {
			continue
		}

		for _, cvariable := range mergedVariables.currentVariables {
			if svariable.Name == cvariable.Name && *svariable.Type == *cvariable.Type {
				// an existing variable has changed - add it the delta.
				svariable.OrganizationId = organizationId
				svariable.ScopeId = id
				svariable.Scope = "SET"

				// if the format hasn't changed - use existing id. Otherwise, keep id empty.
				if !d.HasChange(fmt.Sprintf("variable.%d.format", i)) {
					svariable.Id = cvariable.Id
				}

				payload.ConfigurationPropertiesChanges = append(payload.ConfigurationPropertiesChanges, svariable)

				break
			}
		}
	}

	// Make sure all changes have a scopeId (otherwise the update request will fail).
	for i := range payload.ConfigurationPropertiesChanges {
		payload.ConfigurationPropertiesChanges[i].ScopeId = id
	}

	if _, err := apiClient.ConfigurationSetUpdate(id, &payload); err != nil {
		return diag.Errorf("failed to update a variable set: %v", err)
	}

	return nil
}
