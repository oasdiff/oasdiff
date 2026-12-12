package schemawalk

import (
	"slices"
	"sync"

	"github.com/oasdiff/oasdiff/diff"
)

// Referrers records, for every schema inside a payload or parameter schema,
// the references to it. The walk goes into a schema that several references
// name only through the first, so this is where a check finds the others.
type Referrers struct {
	// arrivals holds, for every schema, the property the walk reached it as,
	// once per reference to it. The first is the one the walk continued
	// through.
	arrivals map[*diff.SchemaDiff][]Property
}

// NewReferrers walks a payload or parameter schema and records the references
// to every schema inside it.
func NewReferrers(root *diff.SchemaDiff) Referrers {
	arrivals := map[*diff.SchemaDiff][]Property{}
	walker{arrive: func(property Property, visit walkVisit) {
		arrivals[visit.schemaDiff] = append(arrivals[visit.schemaDiff], property)
	}}.run(root)
	return Referrers{arrivals: arrivals}
}

// LazyReferrers returns a function that builds the Referrers of root the
// first time it is called, and once: building them walks the whole schema.
func LazyReferrers(root *diff.SchemaDiff) func() Referrers {
	return sync.OnceValue(func() Referrers { return NewReferrers(root) })
}

// Parents returns the schemas that hold a reference to schemaDiff, one per
// reference.
func (r Referrers) Parents(schemaDiff *diff.SchemaDiff) []*diff.SchemaDiff {
	arrivals := r.arrivals[schemaDiff]
	parents := make([]*diff.SchemaDiff, len(arrivals))
	for i, arrival := range arrivals {
		parents[i] = arrival.Parent
	}
	return parents
}

// Objects returns every schema that describes the whole object that
// schemaDiff describes a part of, one per way the walk can reach schemaDiff.
// That is schemaDiff itself where it is referenced as it is, and, where it is
// an allOf branch, each object of the schema whose allOf lists it.
//
// The walk reaches a schema that several references name through the first
// only, so what the walk knows at a property is the object around that one
// reference (Property.Object). Another reference can put the same schema in
// another object, which requires other properties.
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
	for _, arrival := range r.arrivals[schemaDiff] {
		if arrival.AllOfRoot != nil {
			// an allOf branch: its Parent is the schema whose allOf lists it
			r.addObjects(arrival.Parent, visiting, objects)
		} else if !slices.Contains(*objects, schemaDiff) {
			*objects = append(*objects, schemaDiff)
		}
	}
}
