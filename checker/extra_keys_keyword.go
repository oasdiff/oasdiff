package checker

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

// extraKeysKeyword is a keyword that says which keys an object admits beyond
// the ones it declares: additionalProperties or unevaluatedProperties. Its
// value is true, false or a subschema.
type extraKeysKeyword struct {
	name string // as written in a schema
	// value reads the keyword from a schema.
	value func(*openapi3.Schema) openapi3.BoolSchema
	// allowedDiff is the change of the keyword between absent, true and false.
	allowedDiff func(*diff.SchemaDiff) *diff.ValueDiff
	// subschemaDiff is the change of the keyword's subschema.
	subschemaDiff func(*diff.SchemaDiff) *diff.SchemaDiff
	// subschemaHasIds is set for a keyword that reports a subschema set or
	// unset beside true as added or removed. Any change to or from false is
	// narrowed or widened.
	subschemaHasIds bool
}

var (
	extraKeysAdditionalProperties = extraKeysKeyword{
		name:          "additionalProperties",
		value:         func(s *openapi3.Schema) openapi3.BoolSchema { return s.AdditionalProperties },
		allowedDiff:   func(d *diff.SchemaDiff) *diff.ValueDiff { return d.AdditionalPropertiesAllowedDiff },
		subschemaDiff: func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.AdditionalPropertiesDiff },
	}

	extraKeysUnevaluatedProperties = extraKeysKeyword{
		name:            "unevaluatedProperties",
		value:           func(s *openapi3.Schema) openapi3.BoolSchema { return s.UnevaluatedProperties },
		allowedDiff:     func(d *diff.SchemaDiff) *diff.ValueDiff { return d.UnevaluatedPropertiesAllowedDiff },
		subschemaDiff:   func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.UnevaluatedPropertiesDiff },
		subschemaHasIds: true,
	}
)

// mode returns the form the keyword has in schema.
func (k extraKeysKeyword) mode(schema *openapi3.Schema) extraKeysMode {
	if schema == nil {
		return extraKeysAny
	}
	value := k.value(schema)
	if value.Schema != nil {
		return extraKeysSchema
	}
	if value.Has != nil && !*value.Has {
		return extraKeysNone
	}
	return extraKeysAny
}

// change returns the keyword's form in the base and in the revision, and
// whether the form changed. Edits inside an existing subschema are left to
// the subschema traversal.
func (k extraKeysKeyword) change(schemaDiff *diff.SchemaDiff) (from, to extraKeysMode, changed bool) {
	if schemaDiff == nil {
		return
	}
	subschemaDiff := k.subschemaDiff(schemaDiff)
	subschemaSetOrUnset := subschemaDiff != nil && (subschemaDiff.SchemaAdded || subschemaDiff.SchemaDeleted)
	if k.allowedDiff(schemaDiff) == nil && !subschemaSetOrUnset {
		return
	}
	from = k.mode(schemaDiff.Base)
	to = k.mode(schemaDiff.Revision)
	return from, to, from != to
}

// changes reports the body that info describes, and each of its properties,
// if the keyword changed how many extra keys it admits. statusArgs is the
// status of a response, and nothing for a request.
func (k extraKeysKeyword) changes(info mediaTypeInfo, bodyIds, propertyIds extraKeysIds, statusArgs ...any) Changes {
	result := k.schemaChanges(info, info.schemaDiff, info.newChange, bodyIds, nil, statusArgs)

	info.walkProperties(func(p mediaTypePropertyInfo) {
		result = append(result, k.schemaChanges(info, p.propertyDiff, p.newChange, propertyIds, []any{p.FullName()}, statusArgs)...)
	})

	return result
}

// schemaChanges reports one schema, which is a body or a property. The
// message arguments start with nameArgs, the property's name, and end with
// statusArgs.
func (k extraKeysKeyword) schemaChanges(info mediaTypeInfo, schemaDiff *diff.SchemaDiff, newChange newChangeFunc, ids extraKeysIds, nameArgs, statusArgs []any) Changes {
	from, to, changed := k.change(schemaDiff)
	if !changed {
		return nil
	}
	baseSource, revisionSource := location.SchemaFieldSources(info.operationsSources, info.operationItem, schemaDiff, k.name)

	// A subschema set or unset beside true has no forms to show.
	if k.subschemaHasIds && from != extraKeysNone && to != extraKeysNone {
		args := slices.Concat(nameArgs, statusArgs)
		if to == extraKeysSchema {
			return Changes{newChange(ids.added, args, "").WithSources(nil, revisionSource)}
		}
		return Changes{newChange(ids.removed, args, "").WithSources(baseSource, nil)}
	}

	// The remaining changes show the two forms.
	id := ids.widened
	if to > from {
		id = ids.narrowed
	}
	args := slices.Concat(nameArgs, []any{from.String(), to.String()}, statusArgs)
	return Changes{newChange(id, args, "").WithSources(baseSource, revisionSource)}
}
