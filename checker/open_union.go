package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

// openUnionAccepted reports whether every base union around an enum already
// accepted value through another of its anyOf branches, as it does for
// `anyOf: [{enum: [a, b]}, {type: string}]`. A client written against that
// contract already handles any string, so adding the value to the enum does
// not widen what the response can carry.
//
// oneOf is left out: a value that matches two branches is invalid there, so an
// enum that grows into its sibling's values narrows the union. The walk
// reports a shared enum schema once, for every place it is at, so it counts
// as accepted only when every reference to it is such a branch.
func openUnionAccepted(p diffwalk.MediaTypePropertyInfo, value any, references func() schemawalk.References) bool {
	if p.Name != "" {
		return false
	}
	parents, shared := references().Parents(p.FullName())
	if !shared {
		parents = []*diff.SchemaDiff{p.Parent}
	}
	return !slices.ContainsFunc(parents, func(parent *diff.SchemaDiff) bool {
		return !values.AnyOfSiblingAccepts(parent, p.PropertyDiff, value)
	})
}
