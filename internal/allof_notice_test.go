package internal_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oasdiff/oasdiff/internal"
)

const allOfNoticePrefix = "note: a schema with allOf changed"

// A property declared in an allOf branch and made required by the parent is
// not reported without --flatten-allof, so the notice is the only sign.
func Test_AllOfNotice(t *testing.T) {
	for _, command := range []string{
		"oasdiff changelog ../data/allof-notice/base.yaml ../data/allof-notice/revision.yaml",
		"oasdiff breaking ../data/allof-notice/revision.yaml ../data/allof-notice/base.yaml",
		"oasdiff changelog ../data/allof-notice/base.yaml ../data/allof-notice/revision.yaml --format json",
	} {
		var stdout, stderr bytes.Buffer
		require.Zero(t, internal.Run(cmdToArgs(command), &stdout, &stderr), command)
		require.Contains(t, stderr.String(), allOfNoticePrefix, command)
		require.NotContains(t, stdout.String(), allOfNoticePrefix, command)
	}
}

func Test_AllOfNoticeNotShownWhenFlattened(t *testing.T) {
	var stdout, stderr bytes.Buffer
	require.Zero(t, internal.Run(cmdToArgs("oasdiff changelog ../data/allof-notice/base.yaml ../data/allof-notice/revision.yaml --flatten-allof"), &stdout, &stderr))
	require.Empty(t, stderr.String())
	require.Contains(t, stdout.String(), "response-property-became-required")
}

// The note does not depend on what was reported: it is printed next to a
// change that carries the allOf comment too.
func Test_AllOfNoticeShownNextToTheAllOfComment(t *testing.T) {
	var stdout, stderr bytes.Buffer
	require.Zero(t, internal.Run(cmdToArgs("oasdiff changelog ../data/checker/change_under_all_of_base.yaml ../data/checker/change_under_all_of_revision.yaml"), &stdout, &stderr))
	require.Contains(t, stdout.String(), "--flatten-allof")
	require.Contains(t, stderr.String(), allOfNoticePrefix)
}

func Test_AllOfNoticeNotShownWithoutAllOf(t *testing.T) {
	var stderr bytes.Buffer
	require.Zero(t, internal.Run(cmdToArgs("oasdiff changelog ../data/simple3.yaml ../data/simple4.yaml"), &bytes.Buffer{}, &stderr))
	require.Empty(t, stderr.String())
}
