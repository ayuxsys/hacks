package cmd

import (
	"github.com/spf13/cobra"
	"github.com/ayuxsys/hacks/burpminer/pkg/burpminer"
)

func (cmdi *cmdi) NewJavaScriptCmd() *cobra.Command {
	js := &cobra.Command{
		Use:   "js",
		Short: "mine javascript related response",
		Run:   wrapToCobraFn(cmdi.RunJSCmd),
	}
	js.Flags().BoolVarP(&cmdi.js.webcrack, "web-crack", "c", false, "try deobfuscate javascript using webcrack")
	js.Flags().StringVarP(&cmdi.js.writePath, "write", "w", "", "dump/write all javascript to a folder")
	js.Flags().BoolVarP(&cmdi.js.findURLs, "urls", "u", false, "find all javascript urls")
	js.Flags().BoolVarP(&cmdi.js.sourceMap, "map", "m", false, "find and parse .map files")
	return js
}

func (cmdi *cmdi) RunJSCmd() {
	burpminer := burpminer.New(cmdi.xmlFilePath)

	if cmdi.js.findURLs {
		burpminer.PrintJavaScriptURLs()
	}

	if cmdi.js.writePath != "" {
		if cmdi.js.sourceMap {
			if err := burpminer.WriteJavaScriptMapFiles(cmdi.js.writePath); err != nil {
				panic(err)
			}
		} else {
			if err := burpminer.WriteJavaScriptFiles(cmdi.js.writePath, cmdi.js.webcrack); err != nil {
				panic(err)
			}
		}
	}
}
