package checker_test

import (
	"github.com/oasdiff/oasdiff/checker"
)

func changeSummary(changes checker.Changes) map[string]checker.Level {
	result := map[string]checker.Level{}
	for _, c := range changes {
		result[c.GetId()] = c.GetLevel()
	}
	return result
}
