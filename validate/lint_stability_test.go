package validate

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/stretchr/testify/require"
)

func TestStabilityLevelsInOneDocument(t *testing.T) {
	spec := mustLoad(t, `
openapi: 3.1.0
info: { title: t, version: "1" }
paths:
  /a:
    get:
      x-stability-level: experimental
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                type: object
                properties:
                  a/b: {type: string, x-stability-level: unstable}
                  ok: {type: string, x-stability-level: stable}
webhooks:
  event:
    post:
      x-stability-level: 1
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                id: {type: string, x-stability-level: wrong}
      responses:
        "204": {description: ok}
`)
	var sections []string
	for _, f := range Validate(spec, "example.yaml") {
		if f.Id == "invalid-stability-level" {
			require.Equal(t, checker.ERR, f.Level)
			require.Equal(t, "example.yaml", f.Source.File)
			require.NotEmpty(t, f.Fingerprint)
			sections = append(sections, f.Section)
		}
	}
	require.ElementsMatch(t, []string{
		"/paths/~1a/get", "/webhooks/event/post",
		"/paths/~1a/get/responses/200/content/application~1json/schema/properties/a~1b",
		"/webhooks/event/post/requestBody/content/application~1json/schema/properties/id",
	}, sections)
}
