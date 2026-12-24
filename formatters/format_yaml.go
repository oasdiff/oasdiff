package formatters

import (
	"fmt"
	"reflect"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/checker/coverage"
	"github.com/oasdiff/oasdiff/diff"
	"go.yaml.in/yaml/v3"
)

type YAMLFormatter struct {
	notImplementedFormatter
	Localizer checker.Localizer
}

func newYAMLFormatter(l checker.Localizer) YAMLFormatter {
	return YAMLFormatter{
		Localizer: l,
	}
}

func (f YAMLFormatter) RenderDiff(diff *diff.Diff, opts RenderOpts) ([]byte, error) {
	// An empty diff is written as a nil one is, without the line break that
	// marshalling adds.
	if diff.Empty() {
		return []byte(emptyDocFor(diff)), nil
	}
	return printYAML(diff)
}

func (f YAMLFormatter) RenderSummary(diff *diff.Diff, opts RenderOpts) ([]byte, error) {
	return printYAML(diff.GetSummary())
}

func (f YAMLFormatter) RenderChangelog(changes checker.Changes, opts RenderOpts) ([]byte, error) {
	return printYAML(adaptStructure(NewChanges(changes, f.Localizer), opts))
}

func (f YAMLFormatter) RenderCoverage(edits []coverage.Edit, opts RenderOpts) ([]byte, error) {
	return printYAML(edits)
}

func (f YAMLFormatter) RenderCoveragePatterns(patterns []coverage.Pattern, opts RenderOpts) ([]byte, error) {
	return printYAML(patterns)
}

func (f YAMLFormatter) RenderChecks(checks Checks, opts RenderOpts) ([]byte, error) {
	return printYAML(checks)
}

func (f YAMLFormatter) RenderFlatten(spec *openapi3.T, opts RenderOpts) ([]byte, error) {
	return printYAML(spec)
}

func (f YAMLFormatter) RenderValidate(findings Findings, opts RenderOpts) ([]byte, error) {
	return printYAML(findings)
}

func (f YAMLFormatter) SupportedOutputs() []Output {
	return []Output{OutputDiff, OutputSummary, OutputChangelog, OutputChecks, OutputFlatten, OutputValidate}
}

func printYAML(output any) ([]byte, error) {
	if reflect.ValueOf(output).IsNil() {
		return []byte(emptyDocFor(output)), nil
	}

	bytes, err := yaml.Marshal(output)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal YAML: %w", err)
	}

	return bytes, nil
}
