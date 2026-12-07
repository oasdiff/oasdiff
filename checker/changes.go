package checker

type Changes []Change

func (changes Changes) HasLevelOrHigher(level Level) bool {
	for _, change := range changes {
		if change.GetLevel() >= level {
			return true
		}
	}
	return false
}

func (changes Changes) GetLevelCount() map[Level]int {
	counts := map[Level]int{}
	for _, change := range changes {
		level := change.GetLevel()
		counts[level] = counts[level] + 1
	}
	return counts
}

// adjustLevels sets the level of each change in the paths section to what the
// severity law derives at the place the change was found at (see
// ApiChange.adjustLevel).
func (changes Changes) adjustLevels() Changes {
	for i, change := range changes {
		if apiChange, ok := change.(ApiChange); ok {
			changes[i] = apiChange.adjustLevel()
		}
	}
	return changes
}
