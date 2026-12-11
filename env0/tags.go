package env0

import (
	"fmt"
	"strings"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The optional "tags" attribute of a resource. owner names the resource in the description ("environment").
func tagsSchema(owner string) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeMap,
		Description: fmt.Sprintf("the %s's tags. Keys and values may contain letters, digits, spaces and the characters _ . : / + - @ (up to 50 key-value pairs).\nA key may hold several values - join them with a comma and no space (for example: \"eng,payments\").\nTerraform manages the whole set: a tag added outside Terraform (for example in the env0 UI) shows as drift, and the next apply removes it.", owner),
		Optional:    true,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
		ValidateDiagFunc: ValidateTags,
	}
}

// The computed "tags" attribute of a data source. owner names the resource in the description ("environment").
func computedTagsSchema(owner string) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeMap,
		Description: fmt.Sprintf("the %s's tags. A key holding several values returns them joined with a comma", owner),
		Computed:    true,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
	}
}

func tagsToSchema(tags client.Tags) map[string]any {
	res := map[string]any{}

	for key, values := range tags {
		res[key] = strings.Join(values, ",")
	}

	return res
}

func getTagsFromSchema(d *schema.ResourceData) client.Tags {
	tags := client.Tags{}

	for key, value := range d.Get("tags").(map[string]any) {
		tags[key] = strings.Split(value.(string), ",")
	}

	return tags
}
