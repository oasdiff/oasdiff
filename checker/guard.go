package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/rules"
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

// NegatedCommentId explains a level that was reversed because the change is
// under `not`.
const NegatedCommentId = "negated-comment"

// levelByGuards sets each change's level to what the severity law derives at
// the change's location: from the reversed effect if the change is under
// `not`, and with the guards observed there added to its rule's own. The
// negation and the guards that changed the level stay on the change and
// GetComment renders one explanatory sentence for each; those that changed
// nothing are removed so no comment claims an effect it did not have.
func levelByGuards(config *Config, changes Changes) Changes {
	for i, change := range changes {
		if apiChange, ok := change.(ApiChange); ok && (apiChange.negated || len(apiChange.guards) > 0) {
			changes[i] = levelByGuard(config, apiChange)
		}
	}
	return changes
}

// levelByGuard reverses the rule's effect if the change is under `not`, which
// can raise the level as well as lower it. Each observed guard is then
// applied on its own to that effect and the lowest level any of them derives
// is taken; a guard is a fact about the document that is sufficient by itself
// to nullify the effect, so guards combine as a minimum. A level the caller
// set with --severity-levels is not touched.
func levelByGuard(config *Config, apiChange ApiChange) ApiChange {
	rule, ok := ruleById()[apiChange.Id]
	if !ok || config.overriddenLevels[apiChange.Id] {
		apiChange.negated = false
		apiChange.guards = nil
		return apiChange
	}

	effect := rule.Effect
	base := rule.DerivedLevel()
	if apiChange.negated {
		effect = effect.Reversed()
		reversed := rules.DeriveLevel(effect, rule.Direction, rule.Guards...)
		apiChange.negated = reversed != base
		if apiChange.negated {
			base = reversed
			apiChange.Level = reversed
			// the check's own comment explains the verdict that was reversed
			apiChange.Comment = ""
		}
	}

	level := base
	var applied []Guard
	for _, g := range apiChange.guards {
		if derived := rules.DeriveLevel(effect, rule.Direction, append(slices.Clone(rule.Guards), g)...); derived < base {
			applied = append(applied, g)
			level = min(level, derived)
		}
	}

	apiChange.guards = applied
	if level < apiChange.Level {
		apiChange.Level = level
		// the check's own comment explains the verdict the guard replaced,
		// so the guard comment speaks alone
		apiChange.Comment = ""
	}
	return apiChange
}
