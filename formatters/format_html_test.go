package formatters_test

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"testing"

	_ "embed"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/formatters"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func MockLocalizer(id string, args ...any) string {
	switch id {
	case "change_id":
		return "This is a breaking change."
	case "warning_id":
		return "This is a warning."
	case "notice_id":
		return "This is a notice."
	case "comment_id":
		return "comment"
	case "change_two_lines_id":
		return "This is a breaking change.\nThis is a second line."
	case "total-errors":
		return fmt.Sprintf("%d breaking changes: %d %s, %d %s\n", args...)
	case "total-changes":
		return fmt.Sprintf("%d changes: %d %s, %d %s, %d %s\n", args...)
	default:
		return id
	}
}

var htmlFormatter = formatters.HTMLFormatter{
	Localizer: MockLocalizer,
}

func TestHtmlLookup(t *testing.T) {
	f, err := formatters.Lookup(string(formatters.FormatHTML), formatters.DefaultFormatterOpts())
	require.NoError(t, err)
	require.IsType(t, formatters.HTMLFormatter{}, f)
}

func TestHtmlFormatter_RenderDiff(t *testing.T) {
	out, err := htmlFormatter.RenderDiff(nil, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Equal(t, string(out), "<p>No changes</p>\n")
}

func TestHtmlFormatter_RenderChangelog_NoBaseVersion(t *testing.T) {
	testChanges := checker.Changes{
		checker.ApiChange{
			Path:      "/test",
			Operation: "GET",
			Id:        "change_id",
			Level:     checker.ERR,
		},
	}

	f := formatters.HTMLFormatter{Localizer: htmlFormatter.Localizer, RevisionVersion: "2.0.0"}
	out, err := f.RenderChangelog(testChanges, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Contains(t, string(out), "<div class=\"title\">API Changelog n/a vs. 2.0.0</div>")
}

func TestHtmlFormatter_RenderChangelog_WithBaseAndRevisionVersion(t *testing.T) {
	testChanges := checker.Changes{
		checker.ApiChange{
			Path:      "/test",
			Operation: "GET",
			Id:        "change_id",
			Level:     checker.ERR,
		},
	}

	f := formatters.HTMLFormatter{Localizer: htmlFormatter.Localizer, BaseVersion: "1.0.0", RevisionVersion: "2.0.0"}
	out, err := f.RenderChangelog(testChanges, formatters.NewRenderOpts())
	require.NoError(t, err)
	require.Contains(t, string(out), "<div class=\"title\">API Changelog 1.0.0 vs. 2.0.0</div>")
}

func TestHtmlFormatter_RenderChangelog_SecurityAndComponentChanges(t *testing.T) {
	testChanges := checker.Changes{
		checker.SecurityChange{
			Id:    "change_id",
			Level: checker.INFO,
		},
		checker.ComponentChange{
			Id:        "change_id",
			Level:     checker.INFO,
			Component: "securitySchemes",
		},
	}

	out, err := htmlFormatter.RenderChangelog(testChanges, formatters.NewRenderOpts())
	require.NoError(t, err)

	result := string(out)
	require.Contains(t, result, "security")
	require.Contains(t, result, "components")
}

func TestHtmlFormatter_NotImplemented(t *testing.T) {
	var err error

	_, err = htmlFormatter.RenderChecks(formatters.Checks{}, formatters.NewRenderOpts())
	assert.Error(t, err)

	_, err = htmlFormatter.RenderFlatten(nil, formatters.NewRenderOpts())
	assert.Error(t, err)

	_, err = htmlFormatter.RenderSummary(nil, formatters.NewRenderOpts())
	assert.Error(t, err)
}

//go:embed templates/changelog.html
var changelogHtml string

func TestExecuteHtmlTemplate_Err(t *testing.T) {
	tmpl := template.Must(template.New("changelog").Funcs(formatters.HtmlTemplateFuncs()).Parse(changelogHtml))
	tmpl.Tree = nil
	_, err := formatters.ExecuteHtmlTemplate(tmpl, nil, "", "", false, false)
	assert.Error(t, err)
}

func TestHtmlFormatter_RenderChangelog_WithCustomTemplate(t *testing.T) {
	// Create a temporary custom template file
	customTemplate := `<h3>Changes for {{ .GetVersionTitle }}</h3>
{{ range $endpoint, $changes := .APIChanges }}
<h4><code>{{ $endpoint.Operation }} {{ $endpoint.Path }}</code></h4>
<ul>
{{ range $changes }}<li>{{ if .IsBreaking }}<strong>BREAKING</strong> {{ end }}{{ .Text }}</li>
{{ end }}
</ul>
{{ end }}`

	tempDir := t.TempDir()
	templatePath := filepath.Join(tempDir, "custom-changelog.html")
	err := os.WriteFile(templatePath, []byte(customTemplate), 0644)
	require.NoError(t, err)

	testChanges := checker.Changes{
		checker.ApiChange{
			Path:      "/test",
			Operation: "GET",
			Id:        "change_id",
			Level:     checker.ERR,
		},
	}

	opts := formatters.NewRenderOpts()
	opts.TemplatePath = templatePath

	f := formatters.HTMLFormatter{Localizer: htmlFormatter.Localizer, BaseVersion: "1.0.0", RevisionVersion: "2.0.0"}
	out, err := f.RenderChangelog(testChanges, opts)
	require.NoError(t, err)

	result := string(out)
	require.Contains(t, result, "<h3>Changes for 1.0.0 vs. 2.0.0</h3>")
	require.Contains(t, result, "<h4><code>GET /test</code></h4>")
	require.Contains(t, result, "<li>")
}

func TestHtmlFormatter_RenderChangelog_CustomTemplateNotFound(t *testing.T) {
	testChanges := checker.Changes{
		checker.ApiChange{
			Path:      "/test",
			Operation: "GET",
			Id:        "change_id",
			Level:     checker.ERR,
		},
	}

	opts := formatters.NewRenderOpts()
	opts.TemplatePath = "/nonexistent/template.html"

	f := formatters.HTMLFormatter{Localizer: htmlFormatter.Localizer, BaseVersion: "1.0.0", RevisionVersion: "2.0.0"}
	_, err := f.RenderChangelog(testChanges, opts)
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to load custom template")
}

func TestHtmlFormatter_RenderChangelog_InvalidCustomTemplate(t *testing.T) {
	// Create a temporary invalid template file
	invalidTemplate := `{{ .InvalidField `

	tempDir := t.TempDir()
	templatePath := filepath.Join(tempDir, "invalid-template.html")
	err := os.WriteFile(templatePath, []byte(invalidTemplate), 0644)
	require.NoError(t, err)

	testChanges := checker.Changes{
		checker.ApiChange{
			Path:      "/test",
			Operation: "GET",
			Id:        "change_id",
			Level:     checker.ERR,
		},
	}

	opts := formatters.NewRenderOpts()
	opts.TemplatePath = templatePath

	f := formatters.HTMLFormatter{Localizer: htmlFormatter.Localizer, BaseVersion: "1.0.0", RevisionVersion: "2.0.0"}
	_, err = f.RenderChangelog(testChanges, opts)
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to load custom template")
}
