package checker

import (
	"github.com/oasdiff/oasdiff/diff"
)

// propertyGuards reports the document states of a property that qualify a
// verdict under the severity law: a readOnly property does not appear in
// requests, a writeOnly property does not appear in responses.
func propertyGuards(d *diff.SchemaDiff) []Guard {
	var guards []Guard
	if d.Revision.ReadOnly {
		guards = append(guards, GuardReadOnly)
	}
	if d.Revision.WriteOnly {
		guards = append(guards, GuardWriteOnly)
	}
	return guards
}

// guardAdjustment adds a document state observed at the change's location
// to its rule's own guards: a fact about the document that is sufficient by
// itself to nullify the effect.
type guardAdjustment struct {
	guard Guard
}

func (a guardAdjustment) adjust(_ BackwardCompatibilityRule, j judgment) judgment {
	return j.withGuard(a.guard)
}

func (a guardAdjustment) commentId() string {
	return commentId(string(a.guard))
}

func (guardAdjustment) precedence() adjustmentPrecedence {
	return adjustsGuards
}
