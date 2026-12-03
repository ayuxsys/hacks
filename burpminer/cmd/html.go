package cmd

import (
	"github.com/spf13/cobra"
	"github.com/ayuxsys/hacks/burpminer/pkg/burpminer"
)

func (cmdi *cmdi) newHTMLCmd() *cobra.Command {
	htmlCmd := &cobra.Command{
		Use:   "html",
		Short: "mine html related response",
		Run:   cmdi.runHTMLCmd,
	}
	htmlCmd.Flags().StringVarP(&cmdi.html.writePath, "write", "w", "", "Path to dump all the HTML shit")
	return htmlCmd
}

func (cmdi *cmdi) runHTMLCmd(_ *cobra.Command, _ []string) {
	burpminer := burpminer.New(cmdi.xmlFilePath)

	if cmdi.html.writePath != "" {
		burpminer.WriteHTML(cmdi.html.writePath)
	}
}
