package checker

// levelByLocation sets each change's level to what the severity law derives
// at the place the change was found at (see ApiChange.adjustLevel).
func levelByLocation(changes Changes) Changes {
	for i, change := range changes {
		if apiChange, ok := change.(ApiChange); ok {
			changes[i] = apiChange.adjustLevel()
		}
	}
	return changes
}
