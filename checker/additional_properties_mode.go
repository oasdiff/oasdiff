package checker

import "github.com/getkin/kin-openapi/openapi3"

// additionalPropertiesMode orders the three forms of additionalProperties by
// how many extra keys they let through: any (absent or true), only keys
// matching a subschema, or none (false).
type additionalPropertiesMode int

const (
	additionalPropertiesAny additionalPropertiesMode = iota
	additionalPropertiesSchema
	additionalPropertiesNone
)

func getAdditionalPropertiesMode(schema *openapi3.Schema) additionalPropertiesMode {
	if schema == nil {
		return additionalPropertiesAny
	}
	if schema.AdditionalProperties.Schema != nil {
		return additionalPropertiesSchema
	}
	if schema.AdditionalProperties.Has != nil && !*schema.AdditionalProperties.Has {
		return additionalPropertiesNone
	}
	return additionalPropertiesAny
}

func (m additionalPropertiesMode) String() string {
	switch m {
	case additionalPropertiesSchema:
		return "schema"
	case additionalPropertiesNone:
		return "false"
	}
	return "true"
}
