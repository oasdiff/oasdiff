package model

// Finalize completes the changes the checks reported: it names the schema a
// change is in when several properties reach it, sets each level to what the
// place the change was found at leads to, and then caps the level by the
// change's disclaimers. The cap reads the adjusted level, so it runs last.
func Finalize(config *Config, changes Changes) Changes {
	changes = attachSharedSchemas(changes)
	changes = changes.adjustLevels()
	return capByDisclaimers(config, changes)
}
