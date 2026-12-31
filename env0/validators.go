package env0

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/adhocore/gronx"
	"github.com/env0/terraform-provider-env0/client"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ValidateConfigurationPropertySchema(val any, key string) (warns []string, errs []error) {
	value := val.(string)
	if value != string(client.HCL) && value != string(client.Text) && value != string(client.JSON) && value != string(client.ENVIRONMENT_OUTPUT) {
		errs = append(errs, fmt.Errorf("%q can be either \"HCL\", \"JSON\", \"ENVIRONMENT_OUTPUT\" or empty, got: %q", key, value))
	}

	return
}

func ValidateCronExpression(i any, path cty.Path) diag.Diagnostics {
	expr := i.(string)
	parser := gronx.New()
	isValid := parser.IsValid(expr)

	if !isValid {
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity:      diag.Error,
				Summary:       "Invalid cron expression",
				AttributePath: path,
			}}
	}

	return nil
}

func ValidateNotEmptyString(i any, path cty.Path) diag.Diagnostics {
	s := strings.TrimSpace(i.(string))
	if len(s) == 0 {
		return diag.Errorf("may not be empty")
	}

	return nil
}

func ValidateRetries(i any, path cty.Path) diag.Diagnostics {
	retries := i.(int)
	if retries < 1 || retries > 3 {
		return diag.Errorf("retries amount must be between 1 and 3")
	}

	return nil
}

func NewRegexValidator(r string) schema.SchemaValidateDiagFunc {
	return newRegexValidator(r, "must match pattern "+r)
}

func newRegexValidator(r string, requirement string) schema.SchemaValidateDiagFunc {
	cr := regexp.MustCompile(r)

	return func(i any, p cty.Path) diag.Diagnostics {
		if !cr.MatchString(i.(string)) {
			return fieldError(p, requirement)
		}

		return nil
	}
}

// Names the field in the message: inside a dynamic block, Terraform and OpenTofu point only at the resource.
func fieldError(p cty.Path, requirement string) diag.Diagnostics {
	return diag.Diagnostics{{
		Severity:      diag.Error,
		Summary:       strings.TrimSpace(fieldName(p) + " " + requirement),
		AttributePath: p,
	}}
}

func fieldName(p cty.Path) string {
	for i := len(p) - 1; i >= 0; i-- {
		if step, ok := p[i].(cty.GetAttrStep); ok {
			return step.Name
		}
	}

	return ""
}

var instructionFileNameCharacters = regexp.MustCompile(`^[^/\\*?\[\]{}\x00-\x1f\x7f]+$`)

// Matches the API's rule for a policy's drift fix instruction file name.
func ValidateInstructionFileName(i any, p cty.Path) diag.Diagnostics {
	name := i.(string)

	if utf8.RuneCountInString(name) > 255 || name == "." || strings.Contains(name, "..") || !instructionFileNameCharacters.MatchString(name) {
		return fieldError(p, "must be a bare file name of at most 255 characters, with no '/', backslash, '..' or any of '*?[]{}'")
	}

	return nil
}

func NewStringInValidator(allowedValues []string) schema.SchemaValidateDiagFunc {
	return func(i any, p cty.Path) diag.Diagnostics {
		value := i.(string)
		if slices.Contains(allowedValues, value) {
			return nil
		}

		return diag.Errorf("'%s' must be one of: %s", value, strings.Join(allowedValues, ", "))
	}
}

func NewIntInValidator(allowedValues []int) schema.SchemaValidateDiagFunc {
	return func(i any, p cty.Path) diag.Diagnostics {
		value := i.(int)
		if slices.Contains(allowedValues, value) {
			return nil
		}

		return diag.Errorf("must be one of: %s", fmt.Sprint(allowedValues))
	}
}

func NewGreaterThanValidator(greaterThan int) schema.SchemaValidateDiagFunc {
	return func(i any, p cty.Path) diag.Diagnostics {
		value := i.(int)
		if value <= greaterThan {
			return diag.Errorf("%d must be greater than %d", value, greaterThan)
		}

		return nil
	}
}

func NewTerraformVersionValidator() schema.SchemaValidateDiagFunc {
	return newRegexValidator(
		`^(?:[0-9]\.[0-9]{1,2}\.[0-9]{1,2}|RESOLVE_FROM_TERRAFORM_CODE|LATEST_ALLOWED_FROM_CODE|latest)$`,
		"must be a version such as 1.5.7, or RESOLVE_FROM_TERRAFORM_CODE, LATEST_ALLOWED_FROM_CODE or latest",
	)
}

func NewOpenTofuVersionValidator() schema.SchemaValidateDiagFunc {
	return newRegexValidator(
		`(?:^[0-9]\.[0-9]{1,2}\.[0-9]{1,2}(?:-.+)?$)|^RESOLVE_FROM_CODE$|^LATEST_ALLOWED_FROM_CODE$|^latest$`,
		"must be a version such as 1.13.9, or RESOLVE_FROM_CODE, LATEST_ALLOWED_FROM_CODE or latest",
	)
}

func ValidateTtl(i any, path cty.Path) diag.Diagnostics {
	ttl := i.(string)

	_, err := ttlToDuration(&ttl)
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func NewRoleValidator(supportedBuiltInRoles []string) schema.SchemaValidateDiagFunc {
	return func(i any, p cty.Path) diag.Diagnostics {
		role := i.(string)

		if role == "" {
			return diag.Errorf("may not be empty")
		}

		if client.IsCustomRole(role) {
			// Custom role.
			return nil
		}

		// Built-in role. Verify it's in the supported list.
		if slices.Contains(supportedBuiltInRoles, role) {
			// supported.
			return nil
		}

		// not supported.
		return diag.Errorf("the following built-in role '%s' is not supported for this resource, must be one of %s", role, "["+strings.Join(supportedBuiltInRoles, ",")+"]")
	}
}

// A tag value is a comma-joined list of the key's values. A space is legal inside a value, so padding around the
// separator would otherwise be stored verbatim ("eng, payments" -> ["eng", " payments"]) and the environment would
// silently stop matching a filter on "payments". Trimming instead would leave config and state permanently unequal.
// A padded key fails the same way, so it is rejected too.
func ValidateTags(i any, path cty.Path) diag.Diagnostics {
	var diags diag.Diagnostics

	for key, value := range i.(map[string]any) {
		// A padded key has the same silent failure as a padded value: it is stored verbatim and stops matching an unpadded tag filter.
		if key != strings.TrimSpace(key) {
			diags = append(diags, diag.Errorf("tag %q: the key has a leading or trailing space - a space inside a key is legal, but padding is not. If this tag was created outside terraform, drop the padding here and apply to normalize it", key)...)

			continue
		}

		for _, v := range strings.Split(value.(string), ",") {
			if v == "" {
				diags = append(diags, diag.Errorf("tag %q: value %q has an empty entry - a key's values are joined with a comma and no spaces (for example: \"eng,payments\")", key, value)...)

				break
			}

			// A padded value is stored verbatim by the API, and then no longer matches an unpadded tag filter.
			// The environment itself imports fine - it is only the configuration that has to drop the padding.
			if v != strings.TrimSpace(v) {
				diags = append(diags, diag.Errorf("tag %q: value %q has a leading or trailing space - a key's values are joined with a comma and no spaces (for example: \"eng,payments\"). If this tag was created outside terraform, drop the padding here and apply to normalize it", key, value)...)

				break
			}
		}
	}

	return diags
}

// A tag filter is a key, or a key and a value joined with "=". Filters travel to the API joined with a comma, so a
// comma inside one would silently split it in two.
func ValidateTagFilter(i any, path cty.Path) diag.Diagnostics {
	filter := i.(string)

	if strings.Contains(filter, ",") {
		return diag.Errorf("tag filter %q has a comma - list each filter separately (for example: [\"owner\", \"team=eng\"])", filter)
	}

	key, value, hasValue := strings.Cut(filter, "=")
	if key == "" || (hasValue && value == "") {
		return diag.Errorf("tag filter %q is invalid - a filter is a tag key (for example: \"owner\"), or a key and a value joined with '=' (for example: \"team=eng\")", filter)
	}

	// The API matches a padded key or value verbatim, so the filter would silently match nothing - as in ValidateTags.
	if key != strings.TrimSpace(key) || value != strings.TrimSpace(value) {
		return diag.Errorf("tag filter %q has a leading or trailing space around the key or the value - a space inside a key or a value is legal, but padding is not (for example: \"team=eng\", not \"team = eng\")", filter)
	}

	return nil
}

func ValidateUrl(i any, path cty.Path) diag.Diagnostics {
	v := i.(string)

	_, err := url.ParseRequestURI(v)
	if err != nil {
		return diag.Errorf("must be a valid URL: %v", err)
	}

	return nil
}
