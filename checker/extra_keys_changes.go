package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/diff"
)

// extraKeysChanges reports the body that info describes, and each of its properties,
// if keyword changed how many extra keys it admits. statusArgs is the
// status of a response, and nothing for a request.
func extraKeysChanges(keyword object.ExtraKeysKeyword, info diffwalk.MediaTypeInfo, bodyIds, propertyIds extraKeysIds, statusArgs ...any) Changes {
	result := extraKeysSchemaChanges(keyword, info, info.SchemaDiff, info.NewChange, bodyIds, nil, statusArgs)

	info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
		result = append(result, extraKeysSchemaChanges(keyword, info, p.PropertyDiff, p.NewChange, propertyIds, []any{p.FullName()}, statusArgs)...)
	})

	return result
}

// extraKeysSchemaChanges reports one schema, which is a body or a property. The
// message arguments start with nameArgs, the property's name, and end with
// statusArgs.
func extraKeysSchemaChanges(keyword object.ExtraKeysKeyword, info diffwalk.MediaTypeInfo, schemaDiff *diff.SchemaDiff, newChange diffwalk.NewChangeFunc, ids extraKeysIds, nameArgs, statusArgs []any) Changes {
	from, to, changed := keyword.Change(schemaDiff)
	if !changed {
		return nil
	}
	baseSource, revisionSource := location.SchemaFieldSources(info.OpInfo.OperationsSources, info.OpInfo.Operations, schemaDiff, keyword.Name)

	// A subschema set or unset beside true has no forms to show.
	if keyword.SubschemaHasIds && from != object.ExtraKeysNone && to != object.ExtraKeysNone {
		args := slices.Concat(nameArgs, statusArgs)
		if to == object.ExtraKeysSchema {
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
