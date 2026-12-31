package internal

import (
	"io"

	"github.com/oasdiff/oasdiff/checker/localizations"

	"github.com/oasdiff/oasdiff/formatters"
	"github.com/oasdiff/oasdiff/validate"
	"github.com/spf13/cobra"
)

const checksValidateCmd = "checks validate"

// getChecksValidateCmd lists the rules `oasdiff validate` can report, the
// counterpart of `oasdiff checks changelog` for the breaking-change rules.
//
// The IDs are stable API, which is what a CI dashboard needs.
func getChecksValidateCmd() *cobra.Command {

	cmd := cobra.Command{
		Use:               "validate",
		Short:             "Display validate checks",
		Long:              `Display a list of all supported validate checks.`,
		Args:              cobra.NoArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE:              getRun(runChecksValidate),
	}

	// No severity / tags filters: unlike a breaking-change rule, a validate rule
	// carries no tags, and there is no --severity-levels equivalent to reflect.
	addChecksValidateFlags(&cmd)

	return &cmd
}

// addChecksValidateFlags registers the flags for the validate listing: output
// and severity only. The descriptions are plain English rather than localized
// (a finding's text comes from the parser at runtime), so --lang would have
// nothing to translate, and validate rules carry no tags.
func addChecksValidateFlags(cmd *cobra.Command) {
	addChecksFormatFlags(cmd)
	addChecksSeverityFlag(cmd)
}

func runChecksValidate(flags *Flags, stdout io.Writer, _ io.Writer) (bool, *ReturnError) {
	return false, outputValidateRules(stdout, flags)
}

func outputValidateRules(stdout io.Writer, flags *Flags) *ReturnError {

	format := flags.getFormat()

	// The default language, not flags.getLang(): these descriptions are plain
	// English, so the validate listing registers no --lang to read.
	formatter, err := formatters.Lookup(format, formatters.FormatterOpts{
		Language: localizations.LangDefault,
	})
	if err != nil {
		return getErrUnsupportedFormat(format, checksValidateCmd)
	}

	// RuleIDs() is already sorted. Level comes from the same mapping the
	// runtime classifier uses, so the listing cannot advertise a severity a
	// finding won't carry.
	severity := flags.getSeverity()
	ids := validate.RuleIDs()
	checks := make(formatters.Checks, 0, len(ids))
	for _, id := range ids {
		level := validate.RuleLevel(id)
		if !matchSeverity(severity, level) {
			continue
		}
		checks = append(checks, formatters.Check{
			Id:          id,
			Description: validate.RuleDescription(id),
			Level:       level.String(),
		})
	}

	bytes, err := formatter.RenderChecks(checks, formatters.NewRenderOpts())
	if err != nil {
		return getErrFailedPrint(checksValidateCmd+" "+format, err)
	}

	return writeReport(stdout, bytes, checksValidateCmd+" "+format)
}
