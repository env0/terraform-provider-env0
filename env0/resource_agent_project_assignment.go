package env0

import (
	"context"
	"fmt"
	"strings"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type AgentProjectAssignment struct {
	AgentId   string
	ProjectId string
}

const ENV0_DEFAULT = "ENV0_DEFAULT"

func getAgentProjectAssignment(d *schema.ResourceData, meta any) (*AgentProjectAssignment, error) {
	apiClient := meta.(client.ApiClientInterface)

	assignments, err := apiClient.ProjectsAgentsAssignments()
	if err != nil {
		return nil, fmt.Errorf("failed to get project agent assignments: %w", err)
	}

	// If there's no assignment for the project, it should default to the default agent.

	assignment := AgentProjectAssignment{
		AgentId:   assignments.DefaultAgent,
		ProjectId: d.Id(),
	}

	for projectId, agent := range assignments.ProjectsAgents {
		if projectId == assignment.ProjectId {
			assignment.AgentId = agent.(string)

			break
		}
	}

	return &assignment, nil
}

func resourceAgentProjectAssignment() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceAgentProjectAssignmentCreateOrUpdate,
		UpdateContext: resourceAgentProjectAssignmentCreateOrUpdate,
		ReadContext:   resourceAgentProjectAssignmentRead,
		DeleteContext: resourceAgentProjectAssignmentDelete,

		Importer: &schema.ResourceImporter{StateContext: resourceAgentProjectAssignmentImport},

		Description: "assign a runner to a project (multiple self-hosted runners). More details here: https://docs.envzero.com/guides/admin-guide/self-hosted-kubernetes-runner/multiple-self-hosted-runners",

		Schema: map[string]*schema.Schema{
			"agent_id": {
				Type:        schema.TypeString,
				Description: "id of the runner",
				Required:    true,
			},
			"project_id": {
				Type:        schema.TypeString,
				Description: "id of the project",
				Required:    true,
				ForceNew:    true,
			},
		},
	}
}

func resourceAgentProjectAssignmentCreateOrUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	var assignment AgentProjectAssignment
	if err := readResourceData(&assignment, d); err != nil {
		return diag.Errorf("schema resource data deserialization failed: %v", err)
	}

	payload := client.AssignProjectsAgentsAssignmentsPayload{
		assignment.ProjectId: assignment.AgentId,
	}

	if _, err := apiClient.AssignAgentsToProjects(payload); err != nil {
		return diag.Errorf("failed to assign project '%s' to agent '%s': %v", assignment.ProjectId, assignment.AgentId, err)
	}

	d.SetId(assignment.ProjectId)

	return nil
}

func resourceAgentProjectAssignmentRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	assignment, err := getAgentProjectAssignment(d, meta)
	if err != nil {
		return diag.FromErr(err)
	}

	if err := writeResourceData(assignment, d); err != nil {
		return diag.Errorf("schema resource data serialization failed: %v", err)
	}

	return nil
}

func resourceAgentProjectAssignmentDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiClient := meta.(client.ApiClientInterface)

	// When deleting an assignment, revert the project assignment to the default.

	projectId := d.Id()
	if split := strings.Split(projectId, "_"); len(split) == 2 {
		// The implementation has changed This is to derive the project id from older providers where the id was agentId_projectId.
		projectId = split[1]
	}

	payload := client.AssignProjectsAgentsAssignmentsPayload{
		projectId: "ENV0_DEFAULT",
	}

	if _, err := apiClient.AssignAgentsToProjects(payload); err != nil {
		return diag.Errorf("failed to assign project '%s' to back to default agent: %v", d.Id(), err)
	}

	return nil
}

func resourceAgentProjectAssignmentImport(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	apiClient := meta.(client.ApiClientInterface)

	// Validate the project exists.
	if _, err := apiClient.Project(d.Id()); err != nil {
		return nil, fmt.Errorf("unable to get or find a project with id '%s': %w", d.Id(), err)
	}

	assignment, err := getAgentProjectAssignment(d, meta)
	if err != nil {
		return nil, err
	}

	if err := writeResourceData(assignment, d); err != nil {
		return nil, fmt.Errorf("schema resource data serialization failed: %w", err)
	}

	return []*schema.ResourceData{d}, nil
}
