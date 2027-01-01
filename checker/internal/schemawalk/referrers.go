package schemawalk

import (
	"slices"
	"sync"

	"github.com/oasdiff/oasdiff/diff"
)

// Referrers maps each schema inside a payload or parameter schema to the
// properties that reference it, one entry per reference.
//
// The walk goes into a schema once, through the first reference to it, which
// is the first entry. A check that needs the other references finds them
// here.
type Referrers map[*diff.SchemaDiff][]Property

// NewReferrers walks a payload or parameter schema and records the references
// to every schema inside it.
func NewReferrers(root *diff.SchemaDiff) Referrers {
	referrers := Referrers{}
	walker{arrive: func(property Property, visit walkVisit) {
		referrers[visit.schemaDiff] = append(referrers[visit.schemaDiff], property)
	}}.run(root)
	return referrers
}

// LazyReferrers returns a function that builds the Referrers of root the
// first time it is called, and once: building them walks the whole schema.
func LazyReferrers(root *diff.SchemaDiff) func() Referrers {
	return sync.OnceValue(func() Referrers { return NewReferrers(root) })
}

// Parents returns the schemas that hold a reference to schemaDiff, one per
// reference.
func (r Referrers) Parents(schemaDiff *diff.SchemaDiff) []*diff.SchemaDiff {
	parents := make([]*diff.SchemaDiff, len(r[schemaDiff]))
	for i, arrival := range r[schemaDiff] {
		parents[i] = arrival.Parent
	}
	return parents
}

// Objects returns the object schemas that the properties of schemaDiff belong
// to, over every reference to schemaDiff:
//   - schemaDiff itself, where it is referenced directly
//   - the schema whose allOf lists it, where it is an allOf branch. That
//     schema can be an allOf branch too, so the search continues upward.
//
// A check needs all of them because each object has its own list of required
// properties. The walk goes into schemaDiff through its first reference only,
// so Property.Object is the object around that one reference.
func (r Referrers) Objects(schemaDiff *diff.SchemaDiff) []*diff.SchemaDiff {
	var objects []*diff.SchemaDiff
	r.addObjects(schemaDiff, map[*diff.SchemaDiff]bool{}, &objects)
	return objects
}

// addObjects adds the objects of schemaDiff that are not in objects yet.
// visiting ends the walk where an allOf lists a schema that lists it back.
func (r Referrers) addObjects(schemaDiff *diff.SchemaDiff, visiting map[*diff.SchemaDiff]bool, objects *[]*diff.SchemaDiff) {
	if visiting[schemaDiff] {
		return
	}
	visiting[schemaDiff] = true
	for _, arrival := range r[schemaDiff] {
		if arrival.AllOfRoot != nil {
			// an allOf branch: its Parent is the schema whose allOf lists it
			r.addObjects(arrival.Parent, visiting, objects)
		} else if !slices.Contains(*objects, schemaDiff) {
			*objects = append(*objects, schemaDiff)
		}
	}
}

// Enclosing returns schemaDiff and every schema that applies schemaDiff in
// place (through allOf, anyOf, oneOf, if/then/else, or dependentSchemas),
// walking upward across every reference to schemaDiff.
func (r Referrers) Enclosing(schemaDiff *diff.SchemaDiff) []*diff.SchemaDiff {
	var result []*diff.SchemaDiff
	r.addEnclosing(schemaDiff, map[*diff.SchemaDiff]bool{}, &result)
	return result
}

func (r Referrers) addEnclosing(schemaDiff *diff.SchemaDiff, visiting map[*diff.SchemaDiff]bool, result *[]*diff.SchemaDiff) {
	if schemaDiff == nil || visiting[schemaDiff] {
		return
	}
	visiting[schemaDiff] = true
	*result = append(*result, schemaDiff)
	for _, arrival := range r[schemaDiff] {
		if arrival.inPlace && arrival.Parent != nil {
			r.addEnclosing(arrival.Parent, visiting, result)
		}
	}
}
