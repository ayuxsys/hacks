package cmd

import (
	"github.com/spf13/cobra"
	"github.com/ayuxsys/hacks/burpminer/pkg/burpminer"
)

var noopRun = func(cmd *cobra.Command, args []string) error { return nil }

func wrapToCobraFn(fn func()) func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		fn()
	}
}

func (cmdi *cmdi) deferOutputMode() burpminer.Output {
	if cmdi.root.jsonlOutput {
		return burpminer.JsonlOutput
	}
	return burpminer.PrettyOutput
}
