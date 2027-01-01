package diff

import (
	"errors"
	"fmt"

	"github.com/oasdiff/oasdiff/diff/internal/merge"
)

// WebhookPathPrefix starts the path that an operation of a webhook is
// printed with: the name of the webhook follows it.
const WebhookPathPrefix = "webhook:"

// getPathPrefix returns what a path is printed after: nothing for a path,
// and WebhookPathPrefix for the name of a webhook.
func getPathPrefix(webhook bool) string {
	if webhook {
		return WebhookPathPrefix
	}
	return ""
}

// DuplicateEndpointError reports two operations that are the same endpoint
// and have the same x-since-date, so neither can be chosen.
type DuplicateEndpointError struct {
	Method  string
	Path1   string // the path, or the name of the webhook
	Source1 string
	Path2   string
	Source2 string
	Webhook bool
}

func (e *DuplicateEndpointError) Error() string {
	hint := fmt.Sprintf("add the %s extension to specify order", merge.SinceDateExtension)
	// different paths only match because path parameter names are ignored
	if e.Path1 != e.Path2 {
		hint += ", or include path parameter names in endpoint matching with --include-path-params"
	}
	prefix := getPathPrefix(e.Webhook)
	// one spec holds both, so it is named once
	if e.Source1 == e.Source2 {
		return fmt.Sprintf("duplicate endpoint in %s: %s %s%s and %s %s%s. You may %s",
			e.Source1, e.Method, prefix, e.Path1, e.Method, prefix, e.Path2, hint)
	}
	return fmt.Sprintf("duplicate endpoint: %s %s%s in %s and %s %s%s in %s. You may %s",
		e.Method, prefix, e.Path1, e.Source1, e.Method, prefix, e.Path2, e.Source2, hint)
}

// mergeSpecs merges the specs of one side of a comparison. An error of the
// merge is returned as this package reports it.
func mergeSpecs(specs []merge.NamedSpec, config *Config) (*merge.Specs, error) {
	result, err := merge.New(specs, config.IncludePathParams)

	if duplicate, ok := errors.AsType[*merge.DuplicateEndpointError](err); ok {
		return nil, &DuplicateEndpointError{
			Method:  duplicate.Method,
			Path1:   duplicate.Path1,
			Source1: duplicate.Source1,
			Path2:   duplicate.Path2,
			Source2: duplicate.Source2,
			Webhook: duplicate.Webhook,
		}
	}

	if invalid, ok := errors.AsType[*merge.InvalidSinceDateError](err); ok {
		return nil, fmt.Errorf("invalid %s extension value in %s (%s %s), %w",
			merge.SinceDateExtension, invalid.Source, invalid.Method, getPathPrefix(invalid.Webhook)+invalid.Path, invalid.Err)
	}

	return result, err
}
