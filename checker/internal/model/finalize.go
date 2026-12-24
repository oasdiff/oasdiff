package model

// Finalize completes the changes the checks reported. It drops the changes
// that a recognized transition explains, first, so that such a change counts
// toward nothing below. It then names the schema a change is in when several
// properties reach it, sets each level to what the place the change was found
// at leads to, and caps the level by the change's disclaimers. The cap reads
// the adjusted level, so it runs last.
func Finalize(config *Config, changes Changes) Changes {
	changes = changes.dropClaimed()
	changes = attachSharedSchemas(changes)
	changes = changes.adjustLevels()
	return capByDisclaimers(config, changes)
}
