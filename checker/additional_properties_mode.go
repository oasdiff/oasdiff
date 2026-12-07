package checker

import (
	"regexp"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
)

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

// rejectsUndeclaredProperty reports whether schema rejects a key called name
// that its properties do not declare: additionalProperties is false and no
// pattern of patternProperties matches the name. additionalProperties applies
// only to the names that neither properties nor patternProperties cover.
//
// A pattern that does not compile is taken not to match: the patterns are
// ECMA 262 and Go's are RE2, and a name is only known to be admitted when a
// pattern is seen to match it.
func rejectsUndeclaredProperty(schema *openapi3.Schema, name string) bool {
	if getAdditionalPropertiesMode(schema) != additionalPropertiesNone {
		return false
	}
	for pattern := range schema.PatternProperties {
		if matched, err := regexp.MatchString(pattern, name); err == nil && matched {
			return false
		}
	}
	return true
}

// revisionRejectsRemoved reports whether the revision rejects a request that
// still sends a removed property: the object it was removed from has
// additionalProperties: false, which does not admit the name. Where the
// object is open, the property becomes an extra key that is still accepted.
func revisionRejectsRemoved(property schemawalk.Property) bool {
	return property.Parent != nil && rejectsUndeclaredProperty(property.Parent.Revision, property.Name)
}

// baseRejectsAdded reports whether a client that validates a response against
// the base rejects one with an added property: the object it was added to had
// additionalProperties: false, which did not admit the name.
func baseRejectsAdded(property schemawalk.Property) bool {
	return property.Parent != nil && rejectsUndeclaredProperty(property.Parent.Base, property.Name)
}
