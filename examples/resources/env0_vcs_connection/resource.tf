# Create a GitHub Enterprise VCS connection with default runner
resource "env0_vcs_connection" "github_enterprise" {
  name          = "github-enterprise"
  type          = "GitHubEnterprise"
  url           = "https://github.example.com"
  vcs_agent_key = "ENV0_DEFAULT"
}

# Create a GitLab Enterprise VCS connection with custom runner
resource "env0_vcs_connection" "gitlab_enterprise" {
  name          = "gitlab-enterprise"
  type          = "GitLabEnterprise"
  url           = "https://gitlab.example.com"
  vcs_agent_key = "my-custom-agent"
}

# Create a BitBucket Server VCS connection
resource "env0_vcs_connection" "bitbucket_server" {
  name = "bitbucket-server"
  type = "BitBucketServer"
  url  = "https://bitbucket.example.com"
}

# Create an Azure DevOps VCS connection with a managed identity, one per Azure DevOps organization.
# For Azure DevOps with OAuth, authorize the connection in the env0 UI and use the env0_vcs_connection data source.
resource "env0_vcs_connection" "azure_devops" {
  type              = "AzureDevOps"
  tenant_id         = "00000000-0000-0000-0000-000000000000"
  client_id         = "11111111-1111-1111-1111-111111111111"
  organization_name = "my-ado-org"
}
