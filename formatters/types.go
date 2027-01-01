package formatters

import (
	"cmp"
	"fmt"

	"github.com/oasdiff/oasdiff/colorize"
)

type Format string

const (
	FormatYAML          Format = "yaml"
	FormatJSON          Format = "json"
	FormatText          Format = "text"
	FormatMarkup        Format = "markup"
	FormatMarkdown      Format = "markdown"
	FormatSingleLine    Format = "singleline"
	FormatHTML          Format = "html"
	FormatGithubActions Format = "githubactions"
	FormatJUnit         Format = "junit"
	FormatSarif         Format = "sarif"
)

func GetSupportedFormats() []string {
	return []string{
		string(FormatYAML),
		string(FormatJSON),
		string(FormatText),
		string(FormatMarkup),
		string(FormatMarkdown),
		string(FormatSingleLine),
		string(FormatHTML),
		string(FormatGithubActions),
		string(FormatJUnit),
		string(FormatSarif),
	}
}

// FormatterOpts can be used to pass properties to the formatter (e.g. colors)
type FormatterOpts struct {
	Language        string
	BaseVersion     string
	RevisionVersion string
}

// RenderOpts can be used to pass properties to the renderer method
type RenderOpts struct {
	ColorMode    colorize.ColorMode
	WrapInObject bool   // wrap the output in a JSON object with the key "changes"
	TemplatePath string // path to custom template file for changelog generation
	DiffEmpty    bool   // true when the underlying diff found no changes at all
	IsBreaking   bool   // true when invoked via `oasdiff breaking` (vs `changelog`); affects empty-result wording
}

func NewRenderOpts() RenderOpts {
	return RenderOpts{
		ColorMode: colorize.ColorAuto,
	}
}

type TemplateData struct {
	GroupedChanges  ChangesByGroup
	BaseVersion     string
	RevisionVersion string
	DiffEmpty       bool
	IsBreaking      bool
}

// APIChanges returns GroupedChanges.
// Deprecated: Use .GroupedChanges in templates instead. Kept for backward compatibility with custom templates.
func (t TemplateData) APIChanges() ChangesByGroup {
	return t.GroupedChanges
}

// noVersion stands for the version of a side that has none, next to the
// version of the other side.
const noVersion = "n/a"

// GetVersionTitle returns the versions that were compared, for a heading:
// the two versions, a single version when both sides have the same one, or
// an empty string when neither side has a version.
func (t TemplateData) GetVersionTitle() string {
	if t.BaseVersion == t.RevisionVersion {
		return t.BaseVersion
	}

	return fmt.Sprintf("%s vs. %s", cmp.Or(t.BaseVersion, noVersion), cmp.Or(t.RevisionVersion, noVersion))
}
