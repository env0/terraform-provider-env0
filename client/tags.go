package client

// Tags maps a tag key to its values. Environments and templates share the shape and the rules.
// Terraform's TypeMap can't hold lists, so the provider joins a key's values with a comma - the tag charset
// forbids commas, so the join is lossless.
type Tags map[string][]string
