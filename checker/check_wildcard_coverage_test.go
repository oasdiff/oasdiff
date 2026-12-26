package checker_test

import (
	"encoding/json"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWildcardCoverage(t *testing.T) {
	const operation = `openapi: 3.0.3
info: {title: Example, version: "1"}
paths:
  /example:
    post:
`
	const response = `      responses:
        "200": {description: OK}
`
	mediaSpec := func(content string) string {
		return operation + "      requestBody:\n        content:\n" + content + "\n" + response
	}
	statusSpec := func(responses string) string {
		return operation + "      responses:\n" + responses + "\n"
	}
	findings := func(t *testing.T, base, revision string) []string {
		t.Helper()
		left, err := openapi3.NewLoader().LoadFromData([]byte(base))
		require.NoError(t, err)
		right, err := openapi3.NewLoader().LoadFromData([]byte(revision))
		require.NoError(t, err)
		report, err := diff.Get(diff.NewConfig(), left, right)
		require.NoError(t, err)
		before, err := json.Marshal(report.PathsDiff)
		require.NoError(t, err)
		var ids []string
		for _, change := range checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), report, checker.INFO) {
			ids = append(ids, change.GetId())
		}
		after, err := json.Marshal(report.PathsDiff)
		require.NoError(t, err)
		require.Equal(t, before, after, "compatibility checks must preserve the structural diff")
		return ids
	}

	const jsonObject = `          application/json: {schema: {type: object}}`
	const jsonString = `          application/json: {schema: {type: string}}`
	const anyObject = `          "*/*": {schema: {type: object}}`
	const applicationObject = `          "application/*": {schema: {type: object}}`
	const anyString = `          "*/*": {schema: {type: string}}`
	const ok = `        "200": {description: OK}`
	const okDefault = `        default: {description: OK}`
	const okRange = `        "2XX": {description: OK}`

	t.Run("equivalent media type coverage", func(t *testing.T) {
		explicit := mediaSpec(jsonObject + "\n" + anyObject)
		fallback := mediaSpec(anyObject)
		assert.Empty(t, findings(t, explicit, fallback), "remove explicit entry")
		assert.Empty(t, findings(t, fallback, explicit), "add explicit entry")
	})
	t.Run("equivalent response range coverage", func(t *testing.T) {
		explicit := statusSpec(ok + "\n" + okRange)
		fallback := statusSpec(okRange)
		assert.Empty(t, findings(t, explicit, fallback), "remove explicit entry")
		assert.Empty(t, findings(t, fallback, explicit), "add explicit entry")
	})
	t.Run("most specific media range wins", func(t *testing.T) {
		covered := applicationObject + "\n" + anyString
		assert.Empty(t, findings(t, mediaSpec(jsonObject+"\n"+covered), mediaSpec(covered)))
	})
	t.Run("response range takes precedence over default", func(t *testing.T) {
		unexpected := `        default:
          description: Unexpected
          content: {application/json: {schema: {type: string}}}`
		covered := okRange + "\n" + unexpected
		assert.Empty(t, findings(t, statusSpec(ok+"\n"+covered), statusSpec(covered)))
	})
	t.Run("equivalent default response", func(t *testing.T) {
		explicit := statusSpec(ok + "\n" + okDefault)
		fallback := statusSpec(okDefault)
		assert.Empty(t, findings(t, explicit, fallback))
		assert.Empty(t, findings(t, fallback, explicit))
	})
	t.Run("uncovered removals remain visible", func(t *testing.T) {
		const otherMedia = `          text/plain: {schema: {type: string}}`
		require.Contains(t, findings(t, mediaSpec(jsonObject+"\n"+otherMedia), mediaSpec(otherMedia)), checker.RequestBodyMediaTypeRemovedId)
		const otherStatus = `        "201": {description: Created}`
		require.Contains(t, findings(t, statusSpec(ok+"\n"+otherStatus), statusSpec(otherStatus)), checker.ResponseSuccessStatusRemovedId)
	})
	t.Run("response media type coverage", func(t *testing.T) {
		withContent := func(content string) string {
			return statusSpec("        \"200\":\n          description: OK\n          content:\n" + content)
		}
		explicit := withContent("            application/json: {schema: {type: object}}\n            \"*/*\": {schema: {type: object}}")
		fallback := withContent("            \"*/*\": {schema: {type: object}}")
		assert.Empty(t, findings(t, explicit, fallback))
		assert.Empty(t, findings(t, fallback, explicit))
	})
	t.Run("response fallback schema changes remain visible", func(t *testing.T) {
		const explicitObject = `        "200": {description: OK, content: {application/json: {schema: {type: object}}}}`
		const explicitString = `        "200": {description: OK, content: {application/json: {schema: {type: string}}}}`
		const rangeString = `        "2XX": {description: OK, content: {application/json: {schema: {type: string}}}}`
		base := statusSpec(explicitObject + "\n" + rangeString)
		revision := statusSpec(explicitString + "\n" + rangeString)
		fallback := statusSpec(rangeString)
		want := findings(t, base, revision)
		require.NotEmpty(t, want)
		assert.ElementsMatch(t, want, findings(t, base, fallback))
	})

	t.Run("schema introduced by fallback remains visible", func(t *testing.T) {
		const noSchema = `          application/json: {}`
		base := mediaSpec(noSchema + "\n" + anyObject)
		explicit := mediaSpec(jsonObject + "\n" + anyObject)
		want := findings(t, base, explicit)
		require.Contains(t, want, checker.RequestBodyMediaTypeSchemaAddedId)
		assert.ElementsMatch(t, want, findings(t, base, mediaSpec(anyObject)))
	})

	t.Run("media type schema changes remain visible", func(t *testing.T) {
		explicitObject := mediaSpec(jsonObject + "\n" + anyString)
		explicitString := mediaSpec(jsonString + "\n" + anyString)
		fallback := mediaSpec(anyString)
		want := findings(t, explicitObject, explicitString)
		require.NotEmpty(t, want)
		assert.ElementsMatch(t, want, findings(t, explicitObject, fallback))
		want = findings(t, explicitString, explicitObject)
		require.NotEmpty(t, want)
		assert.ElementsMatch(t, want, findings(t, fallback, explicitObject))
	})
}
