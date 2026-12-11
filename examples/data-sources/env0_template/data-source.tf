data "env0_template" "example" {
  name = "Template Name"
}

output "template_team" {
  value = data.env0_template.example.tags["team"]
}
