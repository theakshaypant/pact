package main

import (
	"errors"

	"github.com/spf13/cobra"
)

// selectFlags configure the --select pipeline filter. They are shared by
// resolve and run.
type selectFlags struct {
	name string

	// cmd is the command the flags are bound to, so toName can reject an
	// explicitly empty --select the way eventFlags treats --comment.
	cmd *cobra.Command
}

func (f *selectFlags) bind(cmd *cobra.Command) {
	f.cmd = cmd
	cmd.Flags().StringVar(&f.name, "select", "",
		"resolve and run only the matched PipelineRun with this name or generateName")
}

// toName returns the selected PipelineRun name, rejecting an explicitly
// empty or whitespace-only --select.
func (f *selectFlags) toName() (string, error) {
	if explicitlyEmpty(f.cmd, "select", f.name) {
		return "", errors.New("--select must not be empty or whitespace")
	}
	return f.name, nil
}
