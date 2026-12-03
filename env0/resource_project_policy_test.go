package env0

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"go.uber.org/mock/gomock"
)

func TestUnitProjectPolicyResource(t *testing.T) {
	t.Parallel()

	resourceType := "env0_project_policy"
	resourceName := "test"
	accessor := resourceAccessor(resourceType, resourceName)

	policy := client.Policy{
		Id:                              "id0",
		ProjectId:                       "project0",
		NumberOfEnvironments:            new(1),
		NumberOfEnvironmentsTotal:       new(1),
		IncludeCostEstimation:           true,
		SkipApplyWhenPlanIsEmpty:        true,
		DisableDestroyEnvironments:      true,
		SkipRedundantDeployments:        true,
		UpdatedBy:                       "updater0",
		MaxTtl:                          new("inherit"),
		DefaultTtl:                      new("inherit"),
		ForceRemoteBackend:              true,
		DriftDetectionCron:              "0 4 * * *",
		DriftDetectionEnabled:           true,
		AutoDriftRemediation:            "CODE_TO_CLOUD",
		VcsPrCommentsEnabledDefault:     true,
		OutputsAsInputsEnabled:          true,
		DriftFixInstructionFilesEnabled: true,
		DriftFixInstructionFileName:     new("CLAUDE.md"),
	}

	updatedPolicy := client.Policy{
		Id:                         policy.Id,
		ProjectId:                  policy.ProjectId,
		NumberOfEnvironments:       nil,
		NumberOfEnvironmentsTotal:  nil,
		RequiresApprovalDefault:    false,
		IncludeCostEstimation:      false,
		SkipApplyWhenPlanIsEmpty:   false,
		DisableDestroyEnvironments: false,
		SkipRedundantDeployments:   false,
		UpdatedBy:                  "updater0",
		MaxTtl:                     nil,
		DefaultTtl:                 new("7-h"),
		ForceRemoteBackend:         false,
		DriftDetectionCron:         "",
		DriftDetectionEnabled:      false,
		AutoDriftRemediation:       "DISABLED",
	}

	resetPolicy := client.Policy{
		ProjectId:               policy.ProjectId,
		RequiresApprovalDefault: true,
	}

	t.Run("create and update", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id":                          policy.ProjectId,
						"number_of_environments":              *policy.NumberOfEnvironments,
						"number_of_environments_total":        *policy.NumberOfEnvironmentsTotal,
						"requires_approval_default":           policy.RequiresApprovalDefault,
						"include_cost_estimation":             policy.IncludeCostEstimation,
						"skip_apply_when_plan_is_empty":       policy.SkipApplyWhenPlanIsEmpty,
						"disable_destroy_environments":        policy.DisableDestroyEnvironments,
						"skip_redundant_deployments":          policy.SkipRedundantDeployments,
						"run_pull_request_plan_default":       policy.RunPullRequestPlanDefault,
						"continuous_deployment_default":       policy.ContinuousDeploymentDefault,
						"force_remote_backend":                policy.ForceRemoteBackend,
						"drift_detection_cron":                policy.DriftDetectionCron,
						"auto_drift_remediation":              policy.AutoDriftRemediation,
						"vcs_pr_comments_enabled_default":     policy.VcsPrCommentsEnabledDefault,
						"outputs_as_inputs_enabled":           policy.OutputsAsInputsEnabled,
						"drift_fix_instruction_files_enabled": policy.DriftFixInstructionFilesEnabled,
						"drift_fix_instruction_file_name":     *policy.DriftFixInstructionFileName,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "project_id", policy.ProjectId),
						resource.TestCheckResourceAttr(accessor, "number_of_environments", strconv.Itoa(*policy.NumberOfEnvironments)),
						resource.TestCheckResourceAttr(accessor, "number_of_environments_total", strconv.Itoa(*policy.NumberOfEnvironmentsTotal)),
						resource.TestCheckResourceAttr(accessor, "requires_approval_default", strconv.FormatBool(policy.RequiresApprovalDefault)),
						resource.TestCheckResourceAttr(accessor, "include_cost_estimation", strconv.FormatBool(policy.IncludeCostEstimation)),
						resource.TestCheckResourceAttr(accessor, "skip_apply_when_plan_is_empty", strconv.FormatBool(policy.SkipApplyWhenPlanIsEmpty)),
						resource.TestCheckResourceAttr(accessor, "disable_destroy_environments", strconv.FormatBool(policy.DisableDestroyEnvironments)),
						resource.TestCheckResourceAttr(accessor, "skip_redundant_deployments", strconv.FormatBool(policy.SkipRedundantDeployments)),
						resource.TestCheckResourceAttr(accessor, "run_pull_request_plan_default", strconv.FormatBool(policy.RunPullRequestPlanDefault)),
						resource.TestCheckResourceAttr(accessor, "continuous_deployment_default", strconv.FormatBool(policy.ContinuousDeploymentDefault)),
						resource.TestCheckResourceAttr(accessor, "max_ttl", "inherit"),
						resource.TestCheckResourceAttr(accessor, "default_ttl", "inherit"),
						resource.TestCheckResourceAttr(accessor, "force_remote_backend", strconv.FormatBool(policy.ForceRemoteBackend)),
						resource.TestCheckResourceAttr(accessor, "drift_detection_cron", policy.DriftDetectionCron),
						resource.TestCheckResourceAttr(accessor, "auto_drift_remediation", policy.AutoDriftRemediation),
						resource.TestCheckResourceAttr(accessor, "vcs_pr_comments_enabled_default", strconv.FormatBool(policy.VcsPrCommentsEnabledDefault)),
						resource.TestCheckResourceAttr(accessor, "outputs_as_inputs_enabled", strconv.FormatBool(policy.OutputsAsInputsEnabled)),
						resource.TestCheckResourceAttr(accessor, "drift_fix_instruction_files_enabled", "true"),
						resource.TestCheckResourceAttr(accessor, "drift_fix_instruction_file_name", *policy.DriftFixInstructionFileName),
					),
				},
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id":                    updatedPolicy.ProjectId,
						"requires_approval_default":     updatedPolicy.RequiresApprovalDefault,
						"include_cost_estimation":       updatedPolicy.IncludeCostEstimation,
						"skip_apply_when_plan_is_empty": updatedPolicy.SkipApplyWhenPlanIsEmpty,
						"disable_destroy_environments":  updatedPolicy.DisableDestroyEnvironments,
						"skip_redundant_deployments":    updatedPolicy.SkipRedundantDeployments,
						"max_ttl":                       "Infinite",
						"default_ttl":                   *updatedPolicy.DefaultTtl,
						"auto_drift_remediation":        updatedPolicy.AutoDriftRemediation,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "project_id", updatedPolicy.ProjectId),
						resource.TestCheckResourceAttr(accessor, "number_of_environments", "0"),
						resource.TestCheckResourceAttr(accessor, "number_of_environments_total", "0"),
						resource.TestCheckResourceAttr(accessor, "requires_approval_default", strconv.FormatBool(updatedPolicy.RequiresApprovalDefault)),
						resource.TestCheckResourceAttr(accessor, "include_cost_estimation", strconv.FormatBool(updatedPolicy.IncludeCostEstimation)),
						resource.TestCheckResourceAttr(accessor, "skip_apply_when_plan_is_empty", strconv.FormatBool(updatedPolicy.SkipApplyWhenPlanIsEmpty)),
						resource.TestCheckResourceAttr(accessor, "disable_destroy_environments", strconv.FormatBool(updatedPolicy.DisableDestroyEnvironments)),
						resource.TestCheckResourceAttr(accessor, "skip_redundant_deployments", strconv.FormatBool(updatedPolicy.SkipRedundantDeployments)),
						resource.TestCheckResourceAttr(accessor, "max_ttl", "Infinite"),
						resource.TestCheckResourceAttr(accessor, "default_ttl", *updatedPolicy.DefaultTtl),
						resource.TestCheckResourceAttr(accessor, "force_remote_backend", strconv.FormatBool(updatedPolicy.ForceRemoteBackend)),
						resource.TestCheckResourceAttr(accessor, "drift_detection_cron", updatedPolicy.DriftDetectionCron),
						resource.TestCheckResourceAttr(accessor, "auto_drift_remediation", updatedPolicy.AutoDriftRemediation),
						resource.TestCheckResourceAttr(accessor, "vcs_pr_comments_enabled_default", strconv.FormatBool(updatedPolicy.VcsPrCommentsEnabledDefault)),
						resource.TestCheckResourceAttr(accessor, "outputs_as_inputs_enabled", strconv.FormatBool(updatedPolicy.OutputsAsInputsEnabled)),
						resource.TestCheckResourceAttr(accessor, "drift_fix_instruction_files_enabled", "false"),
						resource.TestCheckResourceAttr(accessor, "drift_fix_instruction_file_name", ""),
					),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				// Create
				mock.EXPECT().PolicyUpdate(client.PolicyUpdatePayload{
					ProjectId:                       policy.ProjectId,
					NumberOfEnvironments:            *policy.NumberOfEnvironments,
					NumberOfEnvironmentsTotal:       *policy.NumberOfEnvironmentsTotal,
					RequiresApprovalDefault:         policy.RequiresApprovalDefault,
					IncludeCostEstimation:           policy.IncludeCostEstimation,
					SkipApplyWhenPlanIsEmpty:        policy.SkipApplyWhenPlanIsEmpty,
					DisableDestroyEnvironments:      policy.DisableDestroyEnvironments,
					SkipRedundantDeployments:        policy.SkipRedundantDeployments,
					MaxTtl:                          new("inherit"),
					DefaultTtl:                      new("inherit"),
					ForceRemoteBackend:              true,
					DriftDetectionEnabled:           true,
					DriftDetectionCron:              policy.DriftDetectionCron,
					AutoDriftRemediation:            policy.AutoDriftRemediation,
					VcsPrCommentsEnabledDefault:     policy.VcsPrCommentsEnabledDefault,
					OutputsAsInputsEnabled:          policy.OutputsAsInputsEnabled,
					DriftFixInstructionFilesEnabled: true,
					DriftFixInstructionFileName:     policy.DriftFixInstructionFileName,
				}).Times(1).Return(policy, nil),
				mock.EXPECT().Policy(gomock.Any()).Times(2).Return(policy, nil), // 1 after create, 1 before update
				// Update
				mock.EXPECT().PolicyUpdate(client.PolicyUpdatePayload{
					ProjectId:                  updatedPolicy.ProjectId,
					NumberOfEnvironments:       0,
					NumberOfEnvironmentsTotal:  0,
					RequiresApprovalDefault:    updatedPolicy.RequiresApprovalDefault,
					IncludeCostEstimation:      updatedPolicy.IncludeCostEstimation,
					SkipApplyWhenPlanIsEmpty:   updatedPolicy.SkipApplyWhenPlanIsEmpty,
					DisableDestroyEnvironments: updatedPolicy.DisableDestroyEnvironments,
					SkipRedundantDeployments:   updatedPolicy.SkipRedundantDeployments,
					MaxTtl:                     nil,
					DefaultTtl:                 updatedPolicy.DefaultTtl,
					ForceRemoteBackend:         updatedPolicy.ForceRemoteBackend,
					DriftDetectionEnabled:      updatedPolicy.DriftDetectionEnabled,
					DriftDetectionCron:         updatedPolicy.DriftDetectionCron,
					AutoDriftRemediation:       updatedPolicy.AutoDriftRemediation,
				}).Times(1).Return(updatedPolicy, nil),
				mock.EXPECT().Policy(gomock.Any()).Times(1).Return(updatedPolicy, nil), // 1 after update.
				// Delete
				mock.EXPECT().PolicyUpdate(client.PolicyUpdatePayload{
					ProjectId:                  resetPolicy.ProjectId,
					NumberOfEnvironments:       0,
					NumberOfEnvironmentsTotal:  0,
					RequiresApprovalDefault:    resetPolicy.RequiresApprovalDefault,
					IncludeCostEstimation:      resetPolicy.IncludeCostEstimation,
					SkipApplyWhenPlanIsEmpty:   resetPolicy.SkipApplyWhenPlanIsEmpty,
					DisableDestroyEnvironments: resetPolicy.DisableDestroyEnvironments,
					SkipRedundantDeployments:   resetPolicy.SkipRedundantDeployments,
					ForceRemoteBackend:         resetPolicy.ForceRemoteBackend,
					MaxTtl:                     new("inherit"),
					DefaultTtl:                 new("inherit"),
				}).Times(1).Return(resetPolicy, nil),
			)
		})
	})

	t.Run("requires_approval_default default is true", func(t *testing.T) {
		expectedPolicy := client.Policy{
			Id:                         "id0",
			ProjectId:                  "project0",
			NumberOfEnvironments:       new(1),
			NumberOfEnvironmentsTotal:  new(1),
			RequiresApprovalDefault:    true,
			IncludeCostEstimation:      true,
			SkipApplyWhenPlanIsEmpty:   true,
			DisableDestroyEnvironments: true,
			SkipRedundantDeployments:   true,
			UpdatedBy:                  "updater0",
			AutoDriftRemediation:       "DISABLED",
			MaxTtl:                     new("inherit"),
			DefaultTtl:                 new("inherit"),
		}

		testCaseForDefault := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id":                    policy.ProjectId,
						"number_of_environments":        *policy.NumberOfEnvironments,
						"number_of_environments_total":  *policy.NumberOfEnvironmentsTotal,
						"include_cost_estimation":       policy.IncludeCostEstimation,
						"skip_apply_when_plan_is_empty": policy.SkipApplyWhenPlanIsEmpty,
						"disable_destroy_environments":  policy.DisableDestroyEnvironments,
						"skip_redundant_deployments":    policy.SkipRedundantDeployments,
						"run_pull_request_plan_default": policy.RunPullRequestPlanDefault,
						"continuous_deployment_default": policy.ContinuousDeploymentDefault,
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "project_id", policy.ProjectId),
						resource.TestCheckResourceAttr(accessor, "number_of_environments", strconv.Itoa(*policy.NumberOfEnvironments)),
						resource.TestCheckResourceAttr(accessor, "number_of_environments_total", strconv.Itoa(*policy.NumberOfEnvironmentsTotal)),
						resource.TestCheckResourceAttr(accessor, "requires_approval_default", strconv.FormatBool(true)),
						resource.TestCheckResourceAttr(accessor, "include_cost_estimation", strconv.FormatBool(policy.IncludeCostEstimation)),
						resource.TestCheckResourceAttr(accessor, "skip_apply_when_plan_is_empty", strconv.FormatBool(policy.SkipApplyWhenPlanIsEmpty)),
						resource.TestCheckResourceAttr(accessor, "disable_destroy_environments", strconv.FormatBool(policy.DisableDestroyEnvironments)),
						resource.TestCheckResourceAttr(accessor, "skip_redundant_deployments", strconv.FormatBool(policy.SkipRedundantDeployments)),
						resource.TestCheckResourceAttr(accessor, "run_pull_request_plan_default", strconv.FormatBool(policy.RunPullRequestPlanDefault)),
						resource.TestCheckResourceAttr(accessor, "continuous_deployment_default", strconv.FormatBool(policy.ContinuousDeploymentDefault)),
					),
				},
			},
		}

		runUnitTest(t, testCaseForDefault, func(mock *client.MockApiClientInterface) {
			mock.EXPECT().PolicyUpdate(client.PolicyUpdatePayload{
				ProjectId:                  policy.ProjectId,
				NumberOfEnvironments:       *policy.NumberOfEnvironments,
				NumberOfEnvironmentsTotal:  *policy.NumberOfEnvironmentsTotal,
				RequiresApprovalDefault:    true,
				IncludeCostEstimation:      policy.IncludeCostEstimation,
				SkipApplyWhenPlanIsEmpty:   policy.SkipApplyWhenPlanIsEmpty,
				DisableDestroyEnvironments: policy.DisableDestroyEnvironments,
				SkipRedundantDeployments:   policy.SkipRedundantDeployments,
				DefaultTtl:                 new("inherit"),
				MaxTtl:                     new("inherit"),
				AutoDriftRemediation:       "DISABLED",
			}).Times(1).Return(policy, nil)

			mock.EXPECT().Policy(gomock.Any()).Times(1).Return(expectedPolicy, nil)

			mock.EXPECT().PolicyUpdate(client.PolicyUpdatePayload{
				ProjectId:                  resetPolicy.ProjectId,
				NumberOfEnvironments:       0,
				NumberOfEnvironmentsTotal:  0,
				RequiresApprovalDefault:    resetPolicy.RequiresApprovalDefault,
				IncludeCostEstimation:      resetPolicy.IncludeCostEstimation,
				SkipApplyWhenPlanIsEmpty:   resetPolicy.SkipApplyWhenPlanIsEmpty,
				DisableDestroyEnvironments: resetPolicy.DisableDestroyEnvironments,
				SkipRedundantDeployments:   resetPolicy.SkipRedundantDeployments,
				MaxTtl:                     new("inherit"),
				DefaultTtl:                 new("inherit"),
			}).Times(1).Return(resetPolicy, nil)
		})
	})

	t.Run("both ttls infinite", func(t *testing.T) {
		infinitePolicy := client.Policy{
			Id:                      "id0",
			ProjectId:               "project0",
			RequiresApprovalDefault: true,
			UpdatedBy:               "updater0",
			AutoDriftRemediation:    "DISABLED",
			// An infinite ttl comes back from the API as a null.
			MaxTtl:     nil,
			DefaultTtl: nil,
		}

		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id":  infinitePolicy.ProjectId,
						"max_ttl":     "Infinite",
						"default_ttl": "Infinite",
					}),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(accessor, "project_id", infinitePolicy.ProjectId),
						resource.TestCheckResourceAttr(accessor, "max_ttl", "Infinite"),
						resource.TestCheckResourceAttr(accessor, "default_ttl", "Infinite"),
					),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				// Both ttls must reach the API as explicit nulls. Omitting them would
				// leave the project on the inherited organization policy.
				mock.EXPECT().PolicyUpdate(client.PolicyUpdatePayload{
					ProjectId:               infinitePolicy.ProjectId,
					RequiresApprovalDefault: true,
					AutoDriftRemediation:    "DISABLED",
					MaxTtl:                  nil,
					DefaultTtl:              nil,
				}).Times(1).Return(infinitePolicy, nil),
				// Reading the nulls back must restore "Infinite", otherwise the
				// post-apply plan would not be empty.
				mock.EXPECT().Policy(gomock.Any()).Times(1).Return(infinitePolicy, nil),
				mock.EXPECT().PolicyUpdate(client.PolicyUpdatePayload{
					ProjectId:               infinitePolicy.ProjectId,
					RequiresApprovalDefault: true,
					MaxTtl:                  new("inherit"),
					DefaultTtl:              new("inherit"),
				}).Times(1).Return(resetPolicy, nil),
			)
		})
	})

	t.Run("empty ttl is treated as inherit, not infinite", func(t *testing.T) {
		inheritPolicy := client.Policy{
			Id:                      "id0",
			ProjectId:               "project0",
			RequiresApprovalDefault: true,
			UpdatedBy:               "updater0",
			AutoDriftRemediation:    "DISABLED",
			MaxTtl:                  new("inherit"),
			DefaultTtl:              new("inherit"),
		}

		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id": inheritPolicy.ProjectId,
						"max_ttl":    "",
					}),
					// An empty max_ttl is read back from the API as "inherit", so it never
					// matches the configured "" - a pre-existing perpetual diff, unrelated
					// to this fix. What matters here is the payload asserted below.
					ExpectNonEmptyPlan: true,
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			// An empty ttl must not become a null - that would silently grant the
			// project an infinite ttl.
			mock.EXPECT().PolicyUpdate(client.PolicyUpdatePayload{
				ProjectId:               inheritPolicy.ProjectId,
				RequiresApprovalDefault: true,
				AutoDriftRemediation:    "DISABLED",
				MaxTtl:                  new("inherit"),
				DefaultTtl:              new("inherit"),
			}).Times(1).Return(inheritPolicy, nil)
			mock.EXPECT().Policy(gomock.Any()).AnyTimes().Return(inheritPolicy, nil)
			mock.EXPECT().PolicyUpdate(client.PolicyUpdatePayload{
				ProjectId:               inheritPolicy.ProjectId,
				RequiresApprovalDefault: true,
				MaxTtl:                  new("inherit"),
				DefaultTtl:              new("inherit"),
			}).Times(1).Return(resetPolicy, nil)
		})
	})

	t.Run("Create Failure - max smaller than default", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id":                    policy.ProjectId,
						"number_of_environments":        *policy.NumberOfEnvironments,
						"number_of_environments_total":  *policy.NumberOfEnvironmentsTotal,
						"include_cost_estimation":       policy.IncludeCostEstimation,
						"skip_apply_when_plan_is_empty": policy.SkipApplyWhenPlanIsEmpty,
						"disable_destroy_environments":  policy.DisableDestroyEnvironments,
						"skip_redundant_deployments":    policy.SkipRedundantDeployments,
						"run_pull_request_plan_default": policy.RunPullRequestPlanDefault,
						"continuous_deployment_default": policy.ContinuousDeploymentDefault,
						"max_ttl":                       "12-h",
						"default_ttl":                   "1-d",
					}),
					ExpectError: regexp.MustCompile("default ttl must not be larger than max ttl"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {})
	})

	t.Run("Create Failure - max smaller than default (Infinite)", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id":                    policy.ProjectId,
						"number_of_environments":        *policy.NumberOfEnvironments,
						"number_of_environments_total":  *policy.NumberOfEnvironmentsTotal,
						"include_cost_estimation":       policy.IncludeCostEstimation,
						"skip_apply_when_plan_is_empty": policy.SkipApplyWhenPlanIsEmpty,
						"disable_destroy_environments":  policy.DisableDestroyEnvironments,
						"skip_redundant_deployments":    policy.SkipRedundantDeployments,
						"run_pull_request_plan_default": policy.RunPullRequestPlanDefault,
						"continuous_deployment_default": policy.ContinuousDeploymentDefault,
						"max_ttl":                       "1-M",
						"default_ttl":                   "Infinite",
					}),
					ExpectError: regexp.MustCompile("default ttl must not be larger than max ttl"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {})
	})

	t.Run("Create Failure - only one is inherit", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id":                    policy.ProjectId,
						"number_of_environments":        *policy.NumberOfEnvironments,
						"number_of_environments_total":  *policy.NumberOfEnvironmentsTotal,
						"include_cost_estimation":       policy.IncludeCostEstimation,
						"skip_apply_when_plan_is_empty": policy.SkipApplyWhenPlanIsEmpty,
						"disable_destroy_environments":  policy.DisableDestroyEnvironments,
						"skip_redundant_deployments":    policy.SkipRedundantDeployments,
						"run_pull_request_plan_default": policy.RunPullRequestPlanDefault,
						"continuous_deployment_default": policy.ContinuousDeploymentDefault,
						"default_ttl":                   "1-d",
					}),
					ExpectError: regexp.MustCompile("max_ttl and default_ttl must both inherit organization settings or override them"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {})
	})

	t.Run("import reads the instruction file settings", func(t *testing.T) {
		importedPolicy := client.Policy{
			Id:                              "id0",
			ProjectId:                       "project0",
			RequiresApprovalDefault:         true,
			UpdatedBy:                       "updater0",
			MaxTtl:                          new("inherit"),
			DefaultTtl:                      new("inherit"),
			AutoDriftRemediation:            "DISABLED",
			DriftFixInstructionFilesEnabled: true,
			DriftFixInstructionFileName:     new("CLAUDE.md"),
		}

		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id":                          importedPolicy.ProjectId,
						"drift_fix_instruction_files_enabled": true,
						"drift_fix_instruction_file_name":     "CLAUDE.md",
					}),
				},
				{
					ResourceName:      accessor,
					ImportState:       true,
					ImportStateId:     importedPolicy.ProjectId,
					ImportStateVerify: true,
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {
			gomock.InOrder(
				mock.EXPECT().PolicyUpdate(gomock.Any()).Times(1).Return(importedPolicy, nil),
				mock.EXPECT().Policy(importedPolicy.ProjectId).MinTimes(1).Return(importedPolicy, nil),
				mock.EXPECT().PolicyUpdate(gomock.Any()).Times(1).Return(resetPolicy, nil),
			)
		})
	})

	t.Run("Create Failure - instruction file name is a path", func(t *testing.T) {
		testCase := resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config: resourceConfigCreate(resourceType, resourceName, map[string]any{
						"project_id":                      policy.ProjectId,
						"drift_fix_instruction_file_name": "docs/AGENTS.md",
					}),
					ExpectError: regexp.MustCompile("drift_fix_instruction_file_name must be a bare file name"),
				},
			},
		}

		runUnitTest(t, testCase, func(mock *client.MockApiClientInterface) {})
	})
}

func TestUnitPolicyInvalidParams(t *testing.T) {
	testCase := resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      resourceConfigCreate("env0_project_policy", "test", map[string]any{"project_id": ""}),
				ExpectError: regexp.MustCompile("may not be empty"),
			},
		},
	}

	runUnitTest(t, testCase, func(mockFunc *client.MockApiClientInterface) {})
}
