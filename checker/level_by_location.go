package checker

// levelByLocation sets each change's level to what the severity law derives
// at the change's location: from the reversed effect if the change is under
// `not`, and with the guards observed there added to its rule's own. A level
// the caller set with --severity-levels is not touched.
func levelByLocation(config *Config, changes Changes) Changes {
	for i, change := range changes {
		apiChange, ok := change.(ApiChange)
		if !ok || (!apiChange.negated && len(apiChange.guards) == 0) {
			continue
		}
		rule, ok := ruleById()[apiChange.Id]
		if !ok || config.overriddenLevels[apiChange.Id] {
			apiChange.negated = false
			apiChange.guards = nil
			changes[i] = apiChange
			continue
		}

		// the guards are judged on the effect the change has where it is
		effect := rule.Effect
		if apiChange.negated {
			effect = effect.Reversed()
		}
		changes[i] = capByGuard(rule, effect, reverseByNegation(rule, apiChange))
	}
	return changes
}
