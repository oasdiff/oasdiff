package validate_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/formatters"
	"github.com/oasdiff/oasdiff/internal/testcases"
	"github.com/oasdiff/oasdiff/load"
	"github.com/oasdiff/oasdiff/validate"
	"github.com/stretchr/testify/require"
)

// casesDir holds the registry of cases: one directory per case, grouped by
// what the cases are about. A case is two files:
//
//	spec.yaml  the spec to validate
//	case.yaml  what the case shows, and the findings oasdiff reports
//
// TestCases runs every case, so adding one takes no Go code. To write or
// refresh the expected findings from what oasdiff reports, run
//
//	UPDATE_CASES=1 go test ./validate -run TestCases
//
// and read the diff of the case.yaml files before committing it.
const casesDir = "../data/validate/cases"

// testCase is the content of a case.yaml.
type testCase struct {
	Description string `yaml:"description"`
	// Findings are every finding of the spec, down to info, in the order
	// oasdiff prints them.
	Findings []expectedFinding `yaml:"findings"`
}

// expectedFinding is a finding as a user sees it, with its location reduced
// to line:column since the file is the case's own.
type expectedFinding struct {
	Id        string `yaml:"id"`
	Level     string `yaml:"level"`
	Text      string `yaml:"text"`
	Comment   string `yaml:"comment,omitempty"`
	Operation string `yaml:"operation,omitempty"`
	Path      string `yaml:"path,omitempty"`
	Section   string `yaml:"section,omitempty"`
	Location  string `yaml:"location,omitempty"`
}

func TestCases(t *testing.T) {
	testcases.Run(t, casesDir, "spec.yaml", func(t *testing.T, dir string) {
		expected := testcases.Read[testCase](t, dir)
		require.NotEmpty(t, expected.Description, "a case says what it shows")

		findings := caseFindings(t, dir)

		if testcases.Updating() {
			expected.Findings = findings
			testcases.Write(t, dir, expected)
			return
		}

		require.Equal(t, expected.Findings, findings)
	})
}

// caseFindings validates the spec of the case in dir and returns the findings
// as a case.yaml lists them.
func caseFindings(t *testing.T, dir string) []expectedFinding {
	t.Helper()

	file := filepath.Join(dir, "spec.yaml")
	specInfo, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource(file))
	require.NoError(t, err)

	findings := validate.Validate(specInfo.Spec, file)

	result := make([]expectedFinding, len(findings))
	for i, finding := range findings {
		result[i] = expectedFinding{
			Id:        finding.Id,
			Level:     finding.Level.String(),
			Text:      finding.Text,
			Comment:   finding.Comment,
			Operation: finding.Operation,
			Path:      finding.Path,
			Section:   finding.Section,
			Location:  caseLocation(finding.Source),
		}
	}
	return result
}

func caseLocation(source formatters.Source) string {
	if source.Line == 0 {
		return ""
	}
	return fmt.Sprintf("%d:%d", source.Line, source.Column)
}
