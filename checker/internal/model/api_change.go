package model

import (
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// ApiChange represnts a change in the Paths Section of an OpenAPI spec
type ApiChange struct {
	CommonChange

	Id          string
	Args        []any
	Comment     string
	Disclaimers []Disclaimer
	Details     string
	Level       Level
	Operation   string
	OperationId string
	Path        string

	// schema is the node the change was computed from, kept so that a
	// recognized transition there can claim the change (see
	// the transition package).
	schema *diff.SchemaDiff
	// root is the payload or parameter schema the walk started from, and
	// propertyPath the path from it the change is reported at, kept so that a
	// change below a schema several properties reach can list the others (see
	// attachSharedSchemas).
	root         *diff.SchemaDiff
	propertyPath string

	// sharedSchema is rendered after Details rather than stored there, so a
	// check that sets its own details does not drop it.
	sharedSchema *SharedSchema
	detail       *detail

	// adjustments are the facts about the place the change was found at
	// that alter how its rule is judged. adjustLevel applies them.
	adjustments adjust.List

	// rule is the rule of the change, or nil if its id has none.
	rule *rules.Rule

	// levelSetByUser is set for a change whose level the caller set with
	// --severity-levels. The adjustments do not apply to it.
	levelSetByUser bool
}

// WebhookPathPrefix starts the path that a change in a webhook is printed
// with, where a change in a path has the path.
const WebhookPathPrefix = diff.WebhookPathPrefix

// NewApiChange returns a change in an operation. path is the path of the
// operation, or the name of its webhook when webhook is true: the change is
// then printed with the name after "webhook:", and its level is derived with
// the request and response sides reversed.
func NewApiChange(id string, config *Config, args []any, comment string, operation *openapi3.Operation, method, path string, webhook bool) ApiChange {
	change := ApiChange{
		Id:          id,
		Level:       config.LevelOf(id),
		Args:        args,
		Comment:     comment,
		OperationId: operation.OperationID,
		Operation:   method,
		Path:        path,
		CommonChange: CommonChange{
			Attributes: getAttributes(config, operation),
		},
		rule:           config.rules[id],
		levelSetByUser: config.overriddenLevels[id],
	}
	if webhook {
		change.Path = WebhookPathPrefix + path
		change.adjustments = change.adjustments.With(adjust.Webhook{})
	}
	return change
}

// WithSchema returns a copy of the ApiChange that records the schema diff the
// change was found in, the root schema the walk started from, and the property
// path of the change (empty for a change to the root itself). A later call
// replaces all three.
func (a ApiChange) WithSchema(root *diff.SchemaDiff, schemaDiff *diff.SchemaDiff, propertyPath string) ApiChange {
	a.root, a.schema, a.propertyPath = root, schemaDiff, propertyPath
	return a
}

// WithOperationId returns a copy of the ApiChange with another operationId
// than that of the operation it was created for.
func (a ApiChange) WithOperationId(operationId string) ApiChange {
	a.OperationId = operationId
	return a
}

// WithSources returns a copy of the ApiChange with BaseSource and RevisionSource populated
func (a ApiChange) WithSources(baseSource, revisionSource *Source) ApiChange {
	a.BaseSource = baseSource
	a.RevisionSource = revisionSource
	return a
}

// WithAdjustments adds facts about the place the change was found at that
// alter how its rule is judged. It is additive and drops duplicates, like
// withDisclaimers. The code that finds a fact decides whether it holds.
func (c ApiChange) WithAdjustments(adjustments adjust.List) ApiChange {
	for _, adjustment := range adjustments {
		c.adjustments = c.adjustments.With(adjustment)
	}
	return c
}

// WithoutAdjustment removes a fact, so it neither changes the level nor adds
// its comment.
func (c ApiChange) WithoutAdjustment(adjustment adjust.Adjustment) ApiChange {
	c.adjustments = c.adjustments.Without(adjustment)
	return c
}

// adjustLevel sets the level to what the severity law derives for the
// change's rule at the place the change was found at, if an adjustment
// changed it. Otherwise the level stays as it is: the rule's stated level
// can deviate from the law.
func (c ApiChange) adjustLevel() ApiChange {
	if level, comments := c.levelAtLocation(); len(comments) > 0 {
		c.Level = level
	}
	return c
}

// levelAtLocation returns the level the adjustments lead to, and the id of
// the comment of each adjustment that changed the level on the way. There are
// no comments if the level is the rule's own, or the caller's.
func (c ApiChange) levelAtLocation() (Level, []string) {
	if c.levelSetByUser || len(c.adjustments) == 0 {
		return c.Level, nil
	}
	if c.rule == nil {
		return c.Level, nil
	}
	return c.adjustments.Apply(*c.rule)
}

// WithoutRule returns a copy of the change with no rule. It is a function and
// not a method so that it is not part of the public type: a test outside this
// package that compares a whole change with a literal needs it, and nothing
// else does.
func WithoutRule(c ApiChange) ApiChange {
	c.rule = nil
	return c
}

// withDisclaimers is additive and drops duplicates: a change can gather the
// same condition from more than one place.
func (c ApiChange) withDisclaimers(disclaimers []Disclaimer) ApiChange {
	for _, d := range disclaimers {
		if !slices.Contains(c.Disclaimers, d) {
			c.Disclaimers = append(c.Disclaimers, d)
		}
	}
	return c
}

// WithAllOfDisclaimers adds the allOf disclaimers for this change, taking the
// change ID from c so it is written once at the call site.
func (c ApiChange) WithAllOfDisclaimers(underAllOf bool, schemaDiff *diff.SchemaDiff) ApiChange {
	return c.withDisclaimers(allOfDisclaimers(underAllOf, schemaDiff, c.rule))
}

type detail struct {
	id    string
	args  []any
	plain string
	next  *detail
}

// PrependDetail keeps the unformatted English details for Go callers and
// sorting. Text renders the same messages in the language of the report.
func PrependDetail(c ApiChange, id string, args ...any) ApiChange {
	c.Details = CombineDetails(NewDefaultLocalizer()(id, args...), c.Details)
	c.detail = &detail{id: id, args: args, plain: c.Details, next: c.detail}
	return c
}

// WithDetails returns a copy of the ApiChange with Details set
func (c ApiChange) WithDetails(details string) ApiChange {
	c.Details = details
	c.detail = nil
	return c
}

// withSharedSchema returns a copy of the ApiChange in a schema several
// properties of its payload reach.
func (c ApiChange) withSharedSchema(shared *SharedSchema) ApiChange {
	c.sharedSchema = shared
	return c
}

// GetSharedSchema is nil unless several of the payload's properties reach the
// schema the change is in or below.
func (c ApiChange) GetSharedSchema() *SharedSchema {
	return c.sharedSchema
}

func getAttributes(config *Config, operation *openapi3.Operation) map[string]any {
	result := map[string]any{}
	for _, tag := range config.Attributes {
		if val, ok := operation.Extensions[tag]; ok {
			result[tag] = val
		}
	}

	if len(result) == 0 {
		return nil
	}

	return result
}

func (c ApiChange) GetSection() string {
	return "paths"
}

func (c ApiChange) IsBreaking() bool {
	return c.GetLevel().IsBreaking()
}

func (c ApiChange) MatchIgnore(ignorePath, ignoreLine string, l Localizer) bool {
	if ignorePath == "" || ignorePath != strings.ToLower(c.Path) ||
		!strings.Contains(ignoreLine, strings.ToLower(c.Operation+" "+c.Path)) {
		return false
	}
	if strings.Contains(ignoreLine, strings.ToLower(c.GetUncolorizedText(l))) {
		return true
	}
	// Older ignore files have English details with unquoted values.
	return c.detail != nil && strings.Contains(ignoreLine, strings.ToLower(c.WithDetails(c.Details).GetUncolorizedText(l)))
}

func (c ApiChange) GetId() string {
	return c.Id
}

func (c ApiChange) GetArgs() []any {
	return c.Args
}

// Text is the change's message, with each argument set apart by format.
func (c ApiChange) Text(l Localizer, format ArgFormat) string {
	return l(c.Id, formattedValues(c.Args, format)...) + c.getDetailsSuffix(l, format)
}

func (c ApiChange) GetUncolorizedText(l Localizer) string {
	return c.Text(l, Quoted)
}

// GetComment explains the change's level: the adjustments that changed it, or
// else the check's own comment, which explains the level the check gave.
func (c ApiChange) GetComment(l Localizer) string {
	_, locationComments := c.levelAtLocation()

	parts := make([]string, 0, 1+len(c.Disclaimers)+len(locationComments))
	if c.Comment != "" && len(locationComments) == 0 {
		parts = append(parts, l(c.Comment))
	}
	for _, d := range c.Disclaimers {
		parts = append(parts, l(commentId(d.String())))
	}
	for _, id := range locationComments {
		parts = append(parts, l(id))
	}
	return strings.Join(parts, " ")
}

// getDetailsSuffix takes the format applied to the message arguments, so a
// value in the details looks the same as one in the message.
func (c ApiChange) getDetailsSuffix(l Localizer, format ArgFormat) string {
	details := c.Details
	if c.detail != nil && c.detail.plain == c.Details {
		var parts []string
		for d := c.detail; d != nil; d = d.next {
			parts = append(parts, l(d.id, formattedValues(d.args, format)...))
		}
		details = strings.Join(parts, " ")
	}
	details = CombineDetails(details, c.sharedSchema.detail(l, format))
	if details == "" {
		return ""
	}
	return " " + details
}

func (c ApiChange) GetLevel() Level {
	return c.Level
}

func (c ApiChange) GetDisclaimers() []Disclaimer {
	return c.Disclaimers
}

func (c ApiChange) GetOperation() string {
	return c.Operation
}

func (c ApiChange) GetOperationId() string {
	return c.OperationId
}

// Subject is the API the change was found on.
func (c ApiChange) Subject() (section, element string) {
	return "API", c.Operation + " " + c.Path
}

func (c ApiChange) GetPath() string {
	return c.Path
}
