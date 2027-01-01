package checker_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/internal/testcases"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

// casesDir holds the registry of cases: one directory per case, grouped by
// what the cases are about. A case is three files:
//
//	base.yaml      the spec before the change
//	revision.yaml  the spec after it
//	case.yaml      what the case shows, and the changes oasdiff reports
//
// A case that is about the diff also states the diff, under diff. To add it
// to a case, write "diff: {}" and refresh the expected results.
//
// A case with the composed option has more specs on a side, each in a file
// whose name begins with base or revision.
//
// TestCases runs every case, so adding one takes no Go code. To write or
// refresh the expected changes from what oasdiff reports, run
//
//	UPDATE_CASES=1 go test ./checker -run TestCases
//
// and read the diff of the case.yaml files before committing it.
const casesDir = "../data/cases"

// testCase is the content of a case.yaml.
type testCase struct {
	Description string      `yaml:"description"`
	Options     caseOptions `yaml:"options,omitempty"`
	// Changes are every change that all the checks together report, down to
	// info, in the order oasdiff prints them.
	Changes []expectedChange `yaml:"changes"`
	// Flattened are the changes reported with allOf flattened, without their
	// locations: a flattened schema is a merged copy, which has no place in
	// the file. It is left out where the changes are the same as Changes, and
	// the test checks that they are.
	// A pointer, so that an empty list, where flattening leaves nothing to
	// report, is written and not taken for a list left out.
	Flattened *[]expectedChange `yaml:"flattened,omitempty"`
	// Diff is what "oasdiff diff" reports, without the endpoints, which
	// repeat the paths. It is stated by a case that is about the diff, and
	// left out by the others, whose diff is not checked.
	Diff any `yaml:"diff,omitempty"`
}

// caseOptions are the options a case runs with, each named after its flag
// on the command line. A case with none runs as the library does by default.
type caseOptions struct {
	DeprecationDaysBeta    uint   `yaml:"deprecation-days-beta,omitempty"`
	DeprecationDaysStable  uint   `yaml:"deprecation-days-stable,omitempty"`
	StabilityLevel         string `yaml:"stability-level,omitempty"`
	FlattenParams          bool   `yaml:"flatten-params,omitempty"`
	CaseInsensitiveHeaders bool   `yaml:"case-insensitive-headers,omitempty"`
	Composed               bool   `yaml:"composed,omitempty"`
}

func (o caseOptions) load() []load.Option {
	var result []load.Option
	if o.FlattenParams {
		result = append(result, load.WithFlattenParams())
	}
	if o.CaseInsensitiveHeaders {
		result = append(result, load.WithLowercaseHeaders())
	}
	return result
}

func (o caseOptions) checker() []checker.Option {
	return []checker.Option{
		checker.WithDeprecation(o.DeprecationDaysBeta, o.DeprecationDaysStable),
		checker.WithStabilityLevel(o.StabilityLevel),
	}
}

// expectedChange is a change as a user sees it: the fields of the changelog,
// with each location reduced to line:column since the file is the case's own.
// In a composed case a side has several files, so the location begins with
// the name of the file.
type expectedChange struct {
	Id          string `yaml:"id"`
	Level       string `yaml:"level"`
	Text        string `yaml:"text"`
	Comment     string `yaml:"comment,omitempty"`
	Operation   string `yaml:"operation,omitempty"`
	OperationId string `yaml:"operationId,omitempty"`
	Path        string `yaml:"path,omitempty"`
	Base        string `yaml:"base,omitempty"`
	Revision    string `yaml:"revision,omitempty"`
}

func TestCases(t *testing.T) {
	testcases.Run(t, casesDir, "base.yaml", func(t *testing.T, dir string) {
		expected := testcases.Read[testCase](t, dir)
		require.NotEmpty(t, expected.Description, "a case says what it shows")

		changes := caseChanges(t, dir, expected.Options)
		flattened := withoutLocations(caseChanges(t, dir, expected.Options, load.WithFlattenAllOf()))

		var reported any
		if expected.Diff != nil {
			reported = caseDiffAsYAML(t, dir, expected.Options)
		}

		if testcases.Updating() {
			expected.Changes, expected.Flattened, expected.Diff = changes, nil, reported
			if !slices.Equal(withoutLocations(changes), flattened) {
				expected.Flattened = &flattened
			}
			testcases.Write(t, dir, expected)
			return
		}

		require.Equal(t, expected.Changes, changes)
		require.Equal(t, expected.Diff, reported, "diff")
		if expected.Flattened == nil {
			require.Equal(t, withoutLocations(expected.Changes), flattened, "with allOf flattened")
		} else {
			require.Equal(t, *expected.Flattened, flattened, "with allOf flattened")
			require.NotEqual(t, withoutLocations(expected.Changes), *expected.Flattened, "flattened repeats changes: leave it out")
		}
	})
}

// caseChanges compares the specs of the case in dir with every check, under
// the options of the case, and returns the changes as a case.yaml lists them.
func caseChanges(t *testing.T, dir string, options caseOptions, loadOptions ...load.Option) []expectedChange {
	t.Helper()

	diffReport := caseDiff(t, dir, options, append(options.load(), loadOptions...))
	changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(options.checker()...), diffReport, checker.INFO)

	localizer := checker.NewDefaultLocalizer()
	result := make([]expectedChange, len(changes))
	for i, change := range changes {
		result[i] = expectedChange{
			Id:          change.GetId(),
			Level:       change.GetLevel().String(),
			Text:        change.GetUncolorizedText(localizer),
			Comment:     change.GetComment(localizer),
			Operation:   change.GetOperation(),
			OperationId: change.GetOperationId(),
			Path:        change.GetPath(),
			Base:        caseLocation(change.GetBaseSource(), options.Composed),
			Revision:    caseLocation(change.GetRevisionSource(), options.Composed),
		}
	}
	return result
}

// caseDiff returns the diff of the case in dir: of base.yaml and
// revision.yaml, or in a composed case of the specs of each side.
func caseDiff(t *testing.T, dir string, options caseOptions, loadOptions []load.Option) *diff.Diff {
	t.Helper()

	if options.Composed {
		base := loadCaseSpecs(t, filepath.Join(dir, "base*.yaml"), loadOptions...)
		revision := loadCaseSpecs(t, filepath.Join(dir, "revision*.yaml"), loadOptions...)
		diffReport, err := diff.GetPathsDiff(diff.NewConfig(), base, revision)
		require.NoError(t, err)
		return diffReport
	}

	base := loadCaseSpec(t, filepath.Join(dir, "base.yaml"), loadOptions...)
	revision := loadCaseSpec(t, filepath.Join(dir, "revision.yaml"), loadOptions...)
	diffReport, err := diff.Get(diff.NewConfig(), base.Spec, revision.Spec)
	require.NoError(t, err)
	return diffReport
}

// caseDiffAsYAML returns the diff of the case in dir as "oasdiff diff" prints
// it in YAML, without the endpoints.
func caseDiffAsYAML(t *testing.T, dir string, options caseOptions) any {
	t.Helper()

	diffReport := caseDiff(t, dir, options, options.load())
	if diffReport.Empty() {
		return map[string]any{}
	}
	withoutEndpoints := *diffReport
	withoutEndpoints.EndpointsDiff = nil

	data, err := yaml.Marshal(withoutEndpoints)
	require.NoError(t, err)
	var result any
	require.NoError(t, yaml.Unmarshal(data, &result))
	return result
}

func loadCaseSpec(t *testing.T, file string, options ...load.Option) *load.SpecInfo {
	t.Helper()
	// a loader of its own: it holds the state of one decode
	specInfo, err := load.NewSpecInfo(newLoaderWithOriginTracking(), load.NewSource(file), options...)
	require.NoError(t, err)
	return specInfo
}

// loadCaseSpecs loads the specs of one side of a composed case, in the order
// of their file names.
func loadCaseSpecs(t *testing.T, pattern string, options ...load.Option) []*load.SpecInfo {
	t.Helper()
	files, err := filepath.Glob(pattern)
	require.NoError(t, err)
	require.NotEmpty(t, files, "no spec matches %s", pattern)

	result := make([]*load.SpecInfo, len(files))
	for i, file := range files {
		result[i] = loadCaseSpec(t, file, options...)
	}
	return result
}

// caseLocation returns a location as a case.yaml states it: line:column, after
// the name of the file where a side has several.
func caseLocation(source *checker.Source, withFile bool) string {
	if source == nil || source.Line == 0 {
		return ""
	}
	location := fmt.Sprintf("%d:%d", source.Line, source.Column)
	if withFile {
		return filepath.Base(source.File) + ":" + location
	}
	return location
}

// withoutLocations returns the changes with no base or revision location.
func withoutLocations(changes []expectedChange) []expectedChange {
	result := slices.Clone(changes)
	for i := range result {
		result[i].Base, result[i].Revision = "", ""
	}
	return result
}
