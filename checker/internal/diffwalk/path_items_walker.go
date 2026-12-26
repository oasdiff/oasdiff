package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
)

// A path item is what a path or a webhook holds: its operations. The three
// walkers below go over the paths and then the webhooks. name is the path,
// or the name of the webhook.

// walkAddedPathItems invokes processor for every path item that the base
// does not have.
func walkAddedPathItems(diffReport *diff.Comparison, processor func(name string, webhook bool, pathItem *openapi3.PathItem)) {
	if diffReport == nil {
		return
	}
	if pathsDiff := diffReport.PathsDiff; pathsDiff != nil {
		for _, path := range pathsDiff.Added {
			if pathItem := pathsDiff.Revision.Value(path); pathItem != nil {
				processor(path, false, pathItem)
			}
		}
	}
	if webhooksDiff := diffReport.WebhooksDiff; webhooksDiff != nil {
		for _, name := range webhooksDiff.Added {
			if pathItem := webhooksDiff.Revision[name]; pathItem != nil {
				processor(name, true, pathItem)
			}
		}
	}
}

// walkRemovedPathItems invokes processor for every path item that the
// revision no longer has.
func walkRemovedPathItems(diffReport *diff.Comparison, processor func(name string, webhook bool, pathItem *openapi3.PathItem)) {
	if diffReport == nil {
		return
	}
	if pathsDiff := diffReport.PathsDiff; pathsDiff != nil {
		for _, path := range pathsDiff.Deleted {
			if pathItem := pathsDiff.Base.Value(path); pathItem != nil {
				processor(path, false, pathItem)
			}
		}
	}
	if webhooksDiff := diffReport.WebhooksDiff; webhooksDiff != nil {
		for _, name := range webhooksDiff.Deleted {
			if pathItem := webhooksDiff.Base[name]; pathItem != nil {
				processor(name, true, pathItem)
			}
		}
	}
}

// walkModifiedPathItems invokes processor for every path item that both
// specs have and that differs between them.
func walkModifiedPathItems(diffReport *diff.Comparison, processor func(name string, webhook bool, pathDiff *diff.PathDiff)) {
	if diffReport == nil {
		return
	}
	if diffReport.PathsDiff != nil {
		for path, pathDiff := range diffReport.PathsDiff.Modified {
			processor(path, false, pathDiff)
		}
	}
	if diffReport.WebhooksDiff != nil {
		for name, pathDiff := range diffReport.WebhooksDiff.Modified {
			processor(name, true, pathDiff)
		}
	}
}
