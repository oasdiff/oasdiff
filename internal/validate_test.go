package internal_test

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"

	"github.com/oasdiff/oasdiff/internal"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

// Happy path: a well-formed minimal spec produces no findings and exit 0.
// The empty representation is format-specific and owned by the formatter,
// not suppressed by the command, so each format still emits valid output.
// The text empty case mirrors changelog's "No changes detected".
func Test_ValidateCmd_NoFindings(t *testing.T) {
	var stdout bytes.Buffer
	require.Zero(t, internal.Run(cmdToArgs("oasdiff validate ../data/validate/valid.yaml"), &stdout, io.Discard))
	require.Contains(t, stdout.String(), "No findings detected")
}

// A valid spec in JSON format yields a valid empty array, not empty output.
func Test_ValidateCmd_NoFindings_JSON(t *testing.T) {
	var stdout bytes.Buffer
	require.Zero(t, internal.Run(cmdToArgs("oasdiff validate -f json ../data/validate/valid.yaml"), &stdout, io.Discard))

	var findings []map[string]any
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &findings))
	require.Empty(t, findings)
}

// A valid spec in YAML format yields a valid empty list, not empty output.
func Test_ValidateCmd_NoFindings_YAML(t *testing.T) {
	var stdout bytes.Buffer
	require.Zero(t, internal.Run(cmdToArgs("oasdiff validate -f yaml ../data/validate/valid.yaml"), &stdout, io.Discard))

	var findings []map[string]any
	require.NoError(t, yaml.Unmarshal(stdout.Bytes(), &findings))
	require.Empty(t, findings)
}

// YAML format produces a marshalled list of findings that round-trips
// through yaml.Unmarshal. Field names match changelog's: id, text, level,
// source (object with file/line/column), fingerprint.
func Test_ValidateCmd_YAMLFormat(t *testing.T) {
	var stdout bytes.Buffer
	require.Equal(t, 1, internal.Run(cmdToArgs("oasdiff validate -f yaml ../data/validate/cases/document/info-version-required/spec.yaml"), &stdout, io.Discard))

	var findings []map[string]any
	require.NoError(t, yaml.Unmarshal(stdout.Bytes(), &findings))
	require.Len(t, findings, 1)
	require.Equal(t, "info-version-required", findings[0]["id"])
	src, ok := findings[0]["source"].(map[string]any)
	require.True(t, ok, "source should be an object")
	require.Equal(t, "../data/validate/cases/document/info-version-required/spec.yaml", src["file"])
	require.Equal(t, 3, findings[0]["level"]) // checker.ERR
	require.Contains(t, findings[0]["text"], "version")
	require.Equal(t, "info", findings[0]["section"])
	require.NotEmpty(t, findings[0]["fingerprint"])
}

// JSON format mirrors the changelog --format json shape: top-level
// bare array, lowercase field names, source as an object, numeric level.
func Test_ValidateCmd_JSONFormat(t *testing.T) {
	var stdout bytes.Buffer
	require.Equal(t, 1, internal.Run(cmdToArgs("oasdiff validate -f json ../data/validate/cases/document/info-version-required/spec.yaml"), &stdout, io.Discard))

	var findings []map[string]any
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &findings))
	require.Len(t, findings, 1)
	require.Equal(t, "info-version-required", findings[0]["id"])
	require.Equal(t, float64(3), findings[0]["level"]) // json numbers decode to float64
	require.Equal(t, "info", findings[0]["section"])
	src, ok := findings[0]["source"].(map[string]any)
	require.True(t, ok, "source should be an object")
	require.Equal(t, "../data/validate/cases/document/info-version-required/spec.yaml", src["file"])
	require.NotEmpty(t, findings[0]["fingerprint"])
}

// Fingerprint is deterministic: running validate twice on the same
// input produces the same fingerprint for the same finding. This is
// the property Pro PR-comment partitioning depends on for matching
// findings across base/revision spec versions.
func Test_ValidateCmd_FingerprintStable(t *testing.T) {
	var out1, out2 bytes.Buffer
	require.Equal(t, 1, internal.Run(cmdToArgs("oasdiff validate -f json ../data/validate/cases/document/info-version-required/spec.yaml"), &out1, io.Discard))
	require.Equal(t, 1, internal.Run(cmdToArgs("oasdiff validate -f json ../data/validate/cases/document/info-version-required/spec.yaml"), &out2, io.Discard))

	var f1, f2 []map[string]any
	require.NoError(t, json.Unmarshal(out1.Bytes(), &f1))
	require.NoError(t, json.Unmarshal(out2.Bytes(), &f2))
	require.Equal(t, f1[0]["fingerprint"], f2[0]["fingerprint"])
}

// githubactions format emits one CI annotation per finding so the
// oasdiff-action validate wrapper can surface violations inline on the
// PR's Files Changed tab. The annotation carries the rule ID as title
// and the finding's file/line/column for anchoring.
func Test_ValidateCmd_GitHubActionsFormat(t *testing.T) {
	var stdout bytes.Buffer
	require.Equal(t, 1, internal.Run(cmdToArgs("oasdiff validate -f githubactions ../data/validate/cases/document/info-version-required/spec.yaml"), &stdout, io.Discard))
	out := stdout.String()
	require.Contains(t, out, "::error ")
	require.Contains(t, out, "title=info-version-required")
	require.Contains(t, out, "file=../data/validate/cases/document/info-version-required/spec.yaml")
	require.Contains(t, out, "line=4")
	require.Contains(t, out, "col=3")
	require.Contains(t, out, "value of version must be a non-empty string")
}

// Severity: a 3.1-only field in an older doc is a portability warning, not a
// hard error. By default (--fail-on error) a warning-only spec passes (exit
// 0) while still printing the finding; --fail-on warning escalates the same
// finding to a failure (exit 1).
func Test_ValidateCmd_SeverityWarnAndFailOn(t *testing.T) {
	var stdout bytes.Buffer
	require.Equal(t, 0, internal.Run(cmdToArgs("oasdiff validate -f yaml ../data/validate/cases/versions/webhooks-field-for-3-1-plus/spec.yaml"), &stdout, io.Discard))

	var findings []map[string]any
	require.NoError(t, yaml.Unmarshal(stdout.Bytes(), &findings))
	require.Len(t, findings, 1)
	require.Equal(t, "webhooks-field-for-3-1-plus", findings[0]["id"])
	require.Equal(t, 2, findings[0]["level"]) // checker.WARN

	require.Equal(t, 1, internal.Run(cmdToArgs("oasdiff validate --fail-on WARN ../data/validate/cases/versions/webhooks-field-for-3-1-plus/spec.yaml"), io.Discard, io.Discard))
}

// Severity: an example that violates its schema is doc-accuracy only, so it
// is info and doesn't fail the command by default.
func Test_ValidateCmd_SeverityInfo(t *testing.T) {
	var stdout bytes.Buffer
	require.Equal(t, 0, internal.Run(cmdToArgs("oasdiff validate -f yaml ../data/validate/cases/schemas/example-violates-schema-in-shared-component/spec.yaml"), &stdout, io.Discard))

	var findings []map[string]any
	require.NoError(t, yaml.Unmarshal(stdout.Bytes(), &findings))
	require.Len(t, findings, 1)
	require.Equal(t, "example-violates-schema", findings[0]["id"])
	require.Equal(t, 1, findings[0]["level"]) // checker.INFO
}

// Text format: header summary line + changelog-style multi-line block.
// The block begins with "error\t[<id>]" so users grep'ing for severity
// can match across both validate and changelog output.
func Test_ValidateCmd_TextFormatHeaderAndBlock(t *testing.T) {
	var stdout bytes.Buffer
	require.Equal(t, 1, internal.Run(cmdToArgs("oasdiff validate ../data/validate/cases/document/info-version-required/spec.yaml"), &stdout, io.Discard))
	require.Contains(t, stdout.String(), "1 findings: 1 error, 0 warning, 0 info")
	require.Contains(t, stdout.String(), "error\t[info-version-required] at ")
}

// Text format renders source as <file>:<line>:<column> when origin is
// available, and as plain <file> otherwise (matching the changelog
// command's location formatting in MultiLineError).
func Test_ValidateCmd_TextFormatLocation(t *testing.T) {
	var stdout bytes.Buffer
	require.Equal(t, 1, internal.Run(cmdToArgs("oasdiff validate ../data/validate/cases/document/info-version-required/spec.yaml"), &stdout, io.Discard))
	require.Contains(t, stdout.String(), "../data/validate/cases/document/info-version-required/spec.yaml:4:3")
}

// A finding whose text has several lines (an example that violates its schema
// prints the schema and the value) keeps every line indented under the
// finding.
func Test_ValidateCmd_TextFormatIndentsMultiLineText(t *testing.T) {
	var stdout bytes.Buffer
	require.Equal(t, 1, internal.Run(cmdToArgs("oasdiff validate --fail-on INFO ../data/openapi-test1.yaml"), &stdout, io.Discard))
	out := stdout.String()
	// The finding is in an operation, so its text is indented one level
	// deeper than the line that names the operation.
	require.Contains(t, out, "\n\t\tSchema:")
	require.Contains(t, out, "\n\t\tValue:")
}

// --color only affects the text output, so pairing it with a non-text
// format is rejected rather than silently ignored (matching changelog).
func Test_ValidateCmd_ColorWithNonTextFormatRejected(t *testing.T) {
	var stderr bytes.Buffer
	require.NotZero(t, internal.Run(cmdToArgs("oasdiff validate --color always -f json ../data/validate/valid.yaml"), io.Discard, &stderr))
	require.Contains(t, stderr.String(), "--color is only relevant with the 'text' format")
}

// Invalid file path → exit 102 (failed-to-load), not 1 (validation finding).
// Distinguishing these matters for CI: load failures and validation
// failures are different incidents.
func Test_ValidateCmd_LoadFailure(t *testing.T) {
	var stderr bytes.Buffer
	require.Equal(t, 102, internal.Run(cmdToArgs("oasdiff validate ../data/validate/does-not-exist.yaml"), io.Discard, &stderr))
	require.Contains(t, stderr.String(), "failed to load")
}
