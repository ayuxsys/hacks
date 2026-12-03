package cmd

import (
	"github.com/spf13/cobra"
	"github.com/ayuxsys/hacks/burpminer/pkg/burpminer"
)

func (cmdi *cmdi) newJsonCmd() *cobra.Command {
	json := &cobra.Command{
		Use:               "json",
		Short:             "mine json related data",
		PersistentPostRun: cmdi.runJson,
		RunE:              noopRun,
	}

	json.Flags().BoolVarP(&cmdi.json.urls, "urls", "u", false, "print urls and methods")
	json.Flags().BoolVarP(&cmdi.json.keys, "keys", "k", false, "extract and print request and response json keys")

	json.AddCommand(cmdi.newWriteCmd())

	return json
}

func (cmdi *cmdi) runJson(_ *cobra.Command, _ []string) {
	miner := burpminer.New(cmdi.xmlFilePath)
	if cmdi.json.keys {
		miner.PrintJsonKeys()
	}

	if cmdi.json.urls {
		miner.PrintJsonURLs(cmdi.deferOutputMode())
	}

	if cmdi.write.folder != "" {
		if cmdi.write.request {
			if err := miner.WriteRequestJson(cmdi.write.folder); err != nil {
				panic(err)
			}
		}
		if cmdi.write.response {
			if err := miner.WriteResponseJson(cmdi.write.folder); err != nil {
				panic(err)
			}
		}
	}
}
