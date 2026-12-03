package cmd

import "github.com/spf13/cobra"

func (cmdi *cmdi) newWriteCmd() *cobra.Command {
	write := &cobra.Command{
		Use:   "write",
		Short: "write data",
		RunE:  noopRun,
	}
	write.PersistentFlags().BoolVarP(&cmdi.write.request, "request", "r", false, "write request data")
	write.PersistentFlags().BoolVarP(&cmdi.write.response, "response", "d", false, "write response data")
	write.PersistentFlags().StringVarP(&cmdi.write.folder, "folder", "f", "", "path to the folder to write data into")
	return write
}
