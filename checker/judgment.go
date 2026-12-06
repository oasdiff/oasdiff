package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/rules"
)

// judgment is what the severity law derives a level from: what the change
// does to the contract, which side of the wire it is judged on, and the
// document states that qualify the verdict.
type judgment struct {
	effect    Effect
	direction Direction
	guards    []Guard
}

// judgmentOf returns the judgment a rule states for its changes, before
// anything about the place a change was found at.
func judgmentOf(rule BackwardCompatibilityRule) judgment {
	return judgment{effect: rule.Effect, direction: rule.Direction, guards: rule.Guards}
}

func (j judgment) level() Level {
	return rules.DeriveLevel(j.effect, j.direction, j.guards...)
}

// withGuard returns the judgment with one more guard. The guards are copied,
// since they start as the rule's own.
func (j judgment) withGuard(guard Guard) judgment {
	j.guards = append(slices.Clone(j.guards), guard)
	return j
}
