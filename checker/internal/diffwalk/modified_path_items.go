package diffwalk

import "github.com/oasdiff/oasdiff/diff"

// walkModifiedPathItems invokes processor for every path, and then every
// webhook, that both specs have and that differs between them. name is the
// path, or the name of the webhook.
func walkModifiedPathItems(diffReport *diff.Diff, processor func(name string, webhook bool, pathDiff *diff.PathDiff)) {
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
