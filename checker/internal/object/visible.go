package object

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/internal/objectschema"
)

// visibleInBaseResponse reports whether the property can reach the response
// root without passing through a writeOnly schema or property declaration.
func visibleInBaseResponse(refs schemawalk.Referrers, schema *diff.SchemaDiff, name string) bool {
	type location struct {
		schema *diff.SchemaDiff
		name   string
	}
	seen := map[location]bool{}
	var visible func(location) bool
	visible = func(at location) bool {
		s := at.schema
		if s == nil {
			return true
		}
		if seen[at] || writeOnly(s.Base) || objectschema.Lookup(s.Base, at.name).WriteOnly {
			return false
		}
		seen[at] = true
		for _, ref := range refs[s] {
			// A branch describes the same object. At a property boundary
			// the annotation to look for is on the enclosing property.
			field := ref.Name
			if ref.Variant || ref.AllOfRoot != nil {
				field = at.name
			}
			if visible(location{ref.Parent, field}) {
				return true
			}
		}
		return len(refs[s]) == 0
	}
	return visible(location{schema, name})
}

func writeOnly(schema *openapi3.Schema) bool {
	return slices.ContainsFunc(objectschema.Branches(schema), func(branch *openapi3.Schema) bool { return branch.WriteOnly })
}
