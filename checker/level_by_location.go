package checker

import "strings"

// levelByLocation sets each change's level to what the severity law derives
// at the place the change was found at (see ApiChange.adjustLevel). A level
// the caller set with --severity-levels is not touched.
func levelByLocation(config *Config, changes Changes) Changes {
	for i, change := range changes {
		apiChange, ok := change.(ApiChange)
		if !ok {
			continue
		}
		// The checks do not know that they run on a webhook: its operations
		// reach them as paths whose name has this prefix.
		if strings.HasPrefix(apiChange.Path, webhookPathPrefix) {
			apiChange.adjustments = apiChange.adjustments.with(webhookAdjustment{})
		}
		if config.overriddenLevels[apiChange.Id] {
			apiChange.adjustments = nil
			changes[i] = apiChange
			continue
		}
		changes[i] = apiChange.adjustLevel()
	}
	return changes
}
