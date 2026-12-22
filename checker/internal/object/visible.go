package object

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/internal/objectschema"
)

// VisibleInBaseResponse reports whether any path to the removed property
// reaches the response root without passing through a writeOnly schema.
func VisibleInBaseResponse(refs schemawalk.Referrers, property schemawalk.Property) bool {
	if ref := property.Parent.Base.Properties[property.Name]; ref != nil && writeOnly(ref.Value) {
		return false
	}
	seen := map[*diff.SchemaDiff]bool{}
	var visible func(*diff.SchemaDiff) bool
	visible = func(s *diff.SchemaDiff) bool {
		if s == nil {
			return true
		}
		if seen[s] || writeOnly(s.Base) {
			return false
		}
		seen[s] = true
		for _, ref := range refs[s] {
			if visible(ref.Parent) {
				return true
			}
		}
		return len(refs[s]) == 0
	}
	return visible(property.Parent)
}

func writeOnly(schema *openapi3.Schema) bool {
	return slices.ContainsFunc(objectschema.Branches(schema), func(branch *openapi3.Schema) bool { return branch.WriteOnly })
}
