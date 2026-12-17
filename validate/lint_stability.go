package validate

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/formatters"
)

// InvalidStabilityLevelID applies to a single spec, even if the invalid value never changed.
const InvalidStabilityLevelID = "invalid-stability-level"

func lintStabilityLevels(spec *openapi3.T, source string) formatters.Findings {
	var findings formatters.Findings
	report := func(section string, extensions map[string]any, origin *openapi3.Origin) {
		err := checker.ValidateStabilityLevel(extensions)
		if err == nil {
			return
		}
		f := formatters.Finding{
			Id:      InvalidStabilityLevelID,
			Text:    err.Error(),
			Level:   RuleLevel(InvalidStabilityLevelID),
			Section: section,
			Source:  formatters.Source{File: source},
		}
		if loc := fieldLoc(origin, diff.XStabilityLevelExtension); loc != nil {
			f.Source.Line, f.Source.Column = loc.Line, loc.Column
		}
		f.Fingerprint = checker.ComputeFingerprint(f.Id, "", section, []any{f.Text})
		findings = append(findings, f)
	}
	escape := strings.NewReplacer("~", "~0", "/", "~1")
	operations := func(prefix string, paths map[string]*openapi3.PathItem) {
		for path, item := range paths {
			if item == nil {
				continue
			}
			for method, op := range item.Operations() {
				if op != nil {
					report(prefix+escape.Replace(path)+"/"+strings.ToLower(method), op.Extensions, op.Origin)
				}
			}
		}
	}
	if spec.Paths != nil {
		operations("/paths/", spec.Paths.Map())
	}
	operations("/webhooks/", spec.Webhooks)
	request, response := schemaReachabilityOf(spec)
	_ = spec.WalkSchemas(func(pointer string, ref *openapi3.SchemaRef) error {
		if request[ref.Value] == 0 && response[ref.Value] == 0 {
			return nil
		}
		for name, prop := range ref.Value.Properties {
			if prop != nil && prop.Value != nil {
				report(pointer+"/properties/"+escape.Replace(name), prop.Value.Extensions, prop.Value.Origin)
			}
		}
		return nil
	})
	return findings
}
