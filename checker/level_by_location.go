package checker

// levelByLocation sets each change's level to what the severity law derives
// at the place the change was found at (see ApiChange.adjustLevel). A level
// the caller set with --severity-levels is not touched.
func levelByLocation(config *Config, changes Changes) Changes {
	for i, change := range changes {
		if apiChange, ok := change.(ApiChange); ok && !config.overriddenLevels[apiChange.Id] {
			changes[i] = apiChange.adjustLevel()
		}
	}
	return changes
}
