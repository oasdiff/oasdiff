package checker

import (
	"cmp"

	"github.com/oasdiff/oasdiff/checker/internal/location"
)

// Source is where a change is in a spec. It is defined with the functions
// that find it, and named here because the change types hold it.
type Source = location.Source

type Change interface {
	GetSection() string
	IsBreaking() bool
	GetId() string
	GetArgs() []any

	// Text is the change's message, with each argument set apart by format.
	// GetUncolorizedText is the plain form of it.
	Text(l Localizer, format ArgFormat) string
	GetUncolorizedText(l Localizer) string
	GetComment(l Localizer) string
	GetLevel() Level

	GetDisclaimers() []Disclaimer
	GetOperation() string
	GetOperationId() string
	GetPath() string

	// Subject is what the change is about: the section it is in, and the
	// element within it, which a report may set apart. The element is empty
	// for a change about a section as a whole.
	Subject() (section, element string)
	GetAttributes() map[string]any

	// Location tracking methods
	GetBaseSource() *Source
	GetRevisionSource() *Source
	MatchIgnore(ignorePath, ignoreLine string, l Localizer) bool
}

func CompareChanges(a, b Change) int {
	// Level descending (most severe first)
	if c := cmp.Compare(a.GetLevel(), b.GetLevel()); c != 0 {
		return -c
	}
	if c := cmp.Compare(a.GetPath(), b.GetPath()); c != 0 {
		return c
	}
	if c := cmp.Compare(a.GetOperation(), b.GetOperation()); c != 0 {
		return c
	}
	if c := cmp.Compare(a.GetId(), b.GetId()); c != 0 {
		return c
	}
	if c := cmp.Compare(len(a.GetArgs()), len(b.GetArgs())); c != 0 {
		return c
	}
	for i, arg := range a.GetArgs() {
		ia := interfaceToString(arg)
		ja := interfaceToString(b.GetArgs()[i])
		if c := cmp.Compare(ia, ja); c != 0 {
			return c
		}
	}
	return cmp.Compare(details(a), details(b))
}

// details is the part of a change's message that is not an argument, such as
// the media type, which is all that tells apart the same change reported for
// two media types.
func details(c Change) string {
	if apiChange, ok := c.(ApiChange); ok {
		return apiChange.Details
	}
	return ""
}
