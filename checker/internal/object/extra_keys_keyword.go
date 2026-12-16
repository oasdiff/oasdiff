package object

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
)

// ExtraKeysKeyword is a keyword that says which keys an object admits beyond
// the ones it declares: additionalProperties or unevaluatedProperties. Its
// value is true, false or a subschema.
type ExtraKeysKeyword struct {
	Name string // as written in a schema
	// value reads the keyword from a schema.
	value func(*openapi3.Schema) openapi3.BoolSchema
	// allowedDiff is the change of the keyword between absent, true and false.
	allowedDiff func(*diff.SchemaDiff) *diff.ValueDiff
	// subschemaDiff is the change of the keyword's subschema.
	subschemaDiff func(*diff.SchemaDiff) *diff.SchemaDiff
	// SubschemaHasIds is set for a keyword that reports a subschema set or
	// unset beside true as added or removed. Any change to or from false is
	// narrowed or widened.
	SubschemaHasIds bool
}

var (
	AdditionalProperties = ExtraKeysKeyword{
		Name:          "additionalProperties",
		value:         func(s *openapi3.Schema) openapi3.BoolSchema { return s.AdditionalProperties },
		allowedDiff:   func(d *diff.SchemaDiff) *diff.ValueDiff { return d.AdditionalPropertiesAllowedDiff },
		subschemaDiff: func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.AdditionalPropertiesDiff },
	}

	UnevaluatedProperties = ExtraKeysKeyword{
		Name:            "unevaluatedProperties",
		value:           func(s *openapi3.Schema) openapi3.BoolSchema { return s.UnevaluatedProperties },
		allowedDiff:     func(d *diff.SchemaDiff) *diff.ValueDiff { return d.UnevaluatedPropertiesAllowedDiff },
		subschemaDiff:   func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.UnevaluatedPropertiesDiff },
		SubschemaHasIds: true,
	}
)

// Mode returns the form the keyword has in schema.
func (k ExtraKeysKeyword) Mode(schema *openapi3.Schema) ExtraKeysMode {
	if schema == nil {
		return ExtraKeysAny
	}
	value := k.value(schema)
	if value.Schema != nil {
		return ExtraKeysSchema
	}
	if value.Has != nil && !*value.Has {
		return ExtraKeysNone
	}
	return ExtraKeysAny
}

// Change returns the keyword's form in the base and in the revision, and
// whether the form changed. Edits inside an existing subschema are left to
// the subschema traversal.
func (k ExtraKeysKeyword) Change(schemaDiff *diff.SchemaDiff) (from, to ExtraKeysMode, changed bool) {
	if schemaDiff == nil {
		return
	}
	subschemaDiff := k.subschemaDiff(schemaDiff)
	subschemaSetOrUnset := subschemaDiff != nil && (subschemaDiff.SchemaAdded || subschemaDiff.SchemaDeleted)
	if k.allowedDiff(schemaDiff) == nil && !subschemaSetOrUnset {
		return
	}
	from = k.Mode(schemaDiff.Base)
	to = k.Mode(schemaDiff.Revision)
	if from == to {
		return from, to, false
	}
	// additionalProperties applies only to names that patternProperties does
	// not cover. When patternProperties provably matches every name, a
	// restriction on that side applies to no key.
	if k.Name == AdditionalProperties.Name {
		if to > from && PatternPropertiesCoversAll(schemaDiff.Revision) {
			return from, to, false
		}
		if to < from && PatternPropertiesCoversAll(schemaDiff.Base) {
			return from, to, false
		}
	}
	return from, to, true
}
