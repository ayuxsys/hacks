package cmd

import (
	"github.com/spf13/cobra"
	"github.com/ayuxsys/hacks/burpminer/pkg/version"
)

var Root *cobra.Command

func init() {
	cobra.EnableTraverseRunHooks = true
	cmdi := &cmdi{}
	Root = cmdi.NewRootCmd()
	Root.SilenceErrors = true
	Root.SilenceUsage = true
}

func (cmdi *cmdi) NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "burpminer",
		Short:   "mine burpsuite xml output for secrets, urls, javascript and more...",
		RunE:    noopRun,
		Version: version.Get(),
	}
	root.PersistentFlags().StringVarP(&cmdi.xmlFilePath, "xml", "x", "", "path to the input xml file")
	root.PersistentFlags().BoolVarP(&cmdi.root.jsonlOutput, "json", "j", false, "output in jsonl")

	root.AddCommand(cmdi.globalCmd())
	root.AddCommand(cmdi.NewJavaScriptCmd())
	root.AddCommand(cmdi.newHTMLCmd())
	root.AddCommand(cmdi.newJsonCmd())

	return root
}
