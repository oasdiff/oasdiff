package checker

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// The types a check produces and is configured by are defined in
// checker/internal/model, so that the code the checks are built on can use
// them without importing the checks. The aliases and functions here keep the
// checker package's public surface unchanged.
type (
	Change          = model.Change
	Changes         = model.Changes
	ApiChange       = model.ApiChange
	ComponentChange = model.ComponentChange
	SecurityChange  = model.SecurityChange
	InfoChange      = model.InfoChange
	CommonChange    = model.CommonChange
	Source          = model.Source
	SharedSchema    = model.SharedSchema
	Disclaimer      = model.Disclaimer

	Config                      = model.Config
	Option                      = model.Option
	BackwardCompatibilityCheck  = model.BackwardCompatibilityCheck
	BackwardCompatibilityChecks = model.BackwardCompatibilityChecks
	StabilityLevel              = model.StabilityLevel

	Localizer = model.Localizer
	ArgFormat = model.ArgFormat
	ColorMode = model.ColorMode
)

const (
	DisclaimerAllOfNotFlattened = model.DisclaimerAllOfNotFlattened

	DefaultBetaDeprecationDays   = model.DefaultBetaDeprecationDays
	DefaultStableDeprecationDays = model.DefaultStableDeprecationDays

	StabilityLevelDraft   = model.StabilityLevelDraft
	StabilityLevelAlpha   = model.StabilityLevelAlpha
	StabilityLevelBeta    = model.StabilityLevelBeta
	StabilityLevelStable  = model.StabilityLevelStable
	DefaultStabilityLevel = model.DefaultStabilityLevel

	StabilityDraft  = model.StabilityDraft
	StabilityAlpha  = model.StabilityAlpha
	StabilityBeta   = model.StabilityBeta
	StabilityStable = model.StabilityStable

	SharedSchemaDetailNameId       = model.SharedSchemaDetailNameId
	SharedSchemaDetailAlsoId       = model.SharedSchemaDetailAlsoId
	SharedSchemaDetailAlsoMoreId   = model.SharedSchemaDetailAlsoMoreId
	SharedSchemaDetailAlsoCyclicId = model.SharedSchemaDetailAlsoCyclicId

	ColorAlways  = model.ColorAlways
	ColorNever   = model.ColorNever
	ColorAuto    = model.ColorAuto
	ColorInvalid = model.ColorInvalid
)

// The rules are registered here, with the checks that report them.
func init() {
	model.SetRuleLookup(func(id string) (rules.Rule, bool) {
		rule, ok := ruleById()[id]
		return rule.Rule, ok
	})
}

// NewConfig creates a new configuration with default values, then
// applies the given options in order.
func NewConfig(checks BackwardCompatibilityChecks, opts ...Option) *Config {
	return model.NewConfig(checks, GetCheckLevels(), opts...)
}

// NewApiChange creates a new ApiChange
func NewApiChange(id string, config *Config, args []any, comment string, operationsSources diff.OperationsSourcesMap, operation *openapi3.Operation, method, path string) ApiChange {
	return model.NewApiChange(id, config, args, comment, operationsSources, operation, method, path)
}

// CompareChanges orders two changes for a report.
func CompareChanges(a, b Change) int {
	return model.CompareChanges(a, b)
}

// NewDefaultLocalizer returns a localizer for the default language.
func NewDefaultLocalizer() Localizer {
	return model.NewDefaultLocalizer()
}

// NewLocalizer returns a localizer for locale.
func NewLocalizer(locale string) Localizer {
	return model.NewLocalizer(locale)
}

// Quoted is the default ArgFormat: it sets an argument apart with backticks.
func Quoted(arg string) string {
	return model.Quoted(arg)
}

func GetSupportedColorValues() []string {
	return model.GetSupportedColorValues()
}

func NewColorMode(color string) (ColorMode, error) {
	return model.NewColorMode(color)
}

func IsColorEnabled(colorMode ColorMode) bool {
	return model.IsColorEnabled(colorMode)
}

// SetPipedOutput overrides piped-output auto-detection; see colorize.
func SetPipedOutput(val *bool) *bool {
	return model.SetPipedOutput(val)
}

// ParseStabilityLevel converts a stability string to a StabilityLevel.
// An empty string is treated as stable (implicit stable).
func ParseStabilityLevel(s string) StabilityLevel {
	return model.ParseStabilityLevel(s)
}

// GetSupportedStabilityLevels returns the list of valid stability level strings.
func GetSupportedStabilityLevels() []string {
	return model.GetSupportedStabilityLevels()
}

// WithSeverityLevels overrides per-check log levels from the given map.
func WithSeverityLevels(severityLevels map[string]Level) Option {
	return model.WithSeverityLevels(severityLevels)
}

// WithDeprecation sets the number of days before sunset for deprecation warnings.
func WithDeprecation(deprecationDaysBeta uint, deprecationDaysStable uint) Option {
	return model.WithDeprecation(deprecationDaysBeta, deprecationDaysStable)
}

// WithSingleCheck sets a single check to be used (replaces the
// constructor's checks argument).
func WithSingleCheck(check BackwardCompatibilityCheck) Option {
	return model.WithSingleCheck(check)
}

// WithChecks sets the list of checks to be used (replaces the
// constructor's checks argument).
func WithChecks(checks BackwardCompatibilityChecks) Option {
	return model.WithChecks(checks)
}

// WithAttributes sets the list of attributes to be used.
func WithAttributes(attributes []string) Option {
	return model.WithAttributes(attributes)
}

// WithStabilityLevel sets the minimum stability level from a string.
// If the level is empty, the config is unchanged.
func WithStabilityLevel(level string) Option {
	return model.WithStabilityLevel(level)
}

func commentId(id string) string {
	return model.CommentId(id)
}

func interfaceToString(arg any) string {
	return model.InterfaceToString(arg)
}

func combineDetails(details ...string) string {
	return model.CombineDetails(details...)
}
