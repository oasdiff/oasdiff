package checker

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/transition"
)

// Transition is the published metadata of one recognized schema transition:
// a multi-edit document shape reported as a single change. The recognition
// itself is in checker/internal/transition; the model carries what it
// recognizes, which kinds of raw findings it claims, and which changes report
// it.
type Transition struct {
	Name        string
	Description string
	Claims      []Kind
	ReportedBy  []string
}

// GetTransitions returns the metadata of every recognized transition.
func GetTransitions() []Transition {
	result := make([]Transition, 0, len(transition.All()))
	for _, t := range transition.All() {
		result = append(result, Transition{
			Name:        t.Name,
			Description: t.Description,
			Claims:      t.Claims(),
			ReportedBy:  reportedBy(t.Name),
		})
	}
	return result
}

// reportedBy returns the ids of the rules that report the transition.
func reportedBy(transition string) []string {
	var result []string
	for _, rule := range GetAllRules() {
		if slices.Contains(rule.Transitions, transition) {
			result = append(result, rule.Id)
		}
	}
	return result
}
