package diff

import (
	"slices"

	"github.com/oasdiff/oasdiff/internal/stability"
)

// Config includes various settings to control the diff
type Config struct {
	MatchPath               string
	UnmatchPath             string
	FilterExtension         string
	PathPrefixBase          string
	PathPrefixRevision      string
	PathStripPrefixBase     string
	PathStripPrefixRevision string
	ExcludeElements         []string
	ExcludeExtensions       []string
	IncludePathParams       bool
	MatchInlineRefs         bool
}

const (
	ExcludeExamplesOption    = "examples"
	ExcludeDescriptionOption = "description"
	ExcludeEndpointsOption   = "endpoints"
	ExcludeTitleOption       = "title"
	ExcludeSummaryOption     = "summary"
	ExcludeExtensionsOption  = "extensions"
	ExcludeTagsOption        = "tags"
	ExcludeServersOption     = "servers"
)

func GetExcludeDiffOptions() []string {
	return []string{
		ExcludeExamplesOption,
		ExcludeDescriptionOption,
		ExcludeEndpointsOption,
		ExcludeTitleOption,
		ExcludeSummaryOption,
		ExcludeExtensionsOption,
		ExcludeTagsOption,
		ExcludeServersOption,
	}
}

// Option configures a Config during NewConfig. Options compose: each
// receives the Config after defaults and prior options have been
// applied.
type Option func(*Config)

// NewConfig returns a default configuration, then applies the given
// options in order.
func NewConfig(opts ...Option) *Config {
	c := &Config{
		MatchInlineRefs: true,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// WithMatchInlineRefs controls whether validation-equivalent inline/$ref
// subschemas under anyOf/oneOf are matched as the same branch.
// Default true. Set to false to restore the previous behaviour where an
// inline-to-$ref refactor of an equivalent component is reported as one
// branch added and one branch removed.
func WithMatchInlineRefs(matchInlineRefs bool) Option {
	return func(c *Config) {
		c.MatchInlineRefs = matchInlineRefs
	}
}

// WithExcludeElements sets the elements (description, summary,
// endpoints, examples, extensions, title, tags) to omit from the diff.
func WithExcludeElements(excludeElements []string) Option {
	return func(c *Config) {
		c.ExcludeElements = excludeElements
	}
}

// WithExcludeExtensions sets specific OpenAPI extension names to omit
// from the diff. Excluding "extensions" with WithExcludeElements omits all of
// them.
func WithExcludeExtensions(excludeExtensions []string) Option {
	return func(c *Config) {
		c.ExcludeExtensions = excludeExtensions
	}
}

func (config *Config) IsExcludeExamples() bool {
	return slices.Contains(config.ExcludeElements, ExcludeExamplesOption)
}

func (config *Config) IsExcludeDescription() bool {
	return slices.Contains(config.ExcludeElements, ExcludeDescriptionOption)
}

func (config *Config) IsExcludeEndpoints() bool {
	return slices.Contains(config.ExcludeElements, ExcludeEndpointsOption)
}

func (config *Config) IsExcludeTitle() bool {
	return slices.Contains(config.ExcludeElements, ExcludeTitleOption)
}

func (config *Config) IsExcludeSummary() bool {
	return slices.Contains(config.ExcludeElements, ExcludeSummaryOption)
}

func (config *Config) IsExcludeExtensions() bool {
	return slices.Contains(config.ExcludeElements, ExcludeExtensionsOption)
}

func (config *Config) IsExcludeTags() bool {
	return slices.Contains(config.ExcludeElements, ExcludeTagsOption)
}

func (config *Config) IsExcludeServers() bool {
	return slices.Contains(config.ExcludeElements, ExcludeServersOption)
}

// IsExcludedExtension checks if a specific extension name should be excluded from diff
func (config *Config) IsExcludedExtension(name string) bool {
	return slices.Contains(config.ExcludeExtensions, name)
}

const (
	SunsetExtension          = "x-sunset"
	XStabilityLevelExtension = stability.Extension
	XExtensibleEnumExtension = "x-extensible-enum"
)
