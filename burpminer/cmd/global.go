package cmd

import (
	"github.com/spf13/cobra"
	"github.com/ayuxsys/hacks/burpminer/pkg/burpminer"
)

func (cmdi *cmdi) globalCmd() *cobra.Command {
	global := &cobra.Command{
		Use:   "global",
		Short: "runs on all request and response data",
		Run:   cmdi.runGlobal,
	}
	global.PersistentFlags().BoolVarP(&cmdi.root.printURLs, "urls", "u", false, "print all urls with methods")
	return global
}

func (cmdi *cmdi) runGlobal(_ *cobra.Command, _ []string) {
	miner := burpminer.New(cmdi.xmlFilePath)
	if cmdi.root.printURLs {
		if cmdi.root.jsonlOutput {
			miner.PrintURLAndMethods(burpminer.JsonlOutput)
		} else {
			miner.PrintURLAndMethods(burpminer.PrettyOutput)
		}
	}
}
