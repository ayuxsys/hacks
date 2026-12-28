package main

import (
	"fmt"
	"os"

	"github.com/ayuxsys/pkg/must"
	"github.com/spf13/pflag"
)

func main() {
	cfgPath := pflag.StringP(
		"config",
		"c",
		must.Eval(os.UserConfigDir())+"/gitdl/config.yaml",
		"path to the config file to load tokens from",
	)
	output := pflag.StringP("output", "o", "", "path to the output file (default: same as target asset)")
	exe := pflag.BoolP("exe", "x", false, "give executable permission to the downloaded file (chmod u+x or 0100)")

	pflag.Parse()

	args := pflag.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: gitdl [flags] <url>")
		pflag.PrintDefaults()
		os.Exit(1)
	}

	url := args[0]

	cfg := LoadCfg(*cfgPath)

	if err := Download(url, cfg, *output); err != nil {
		panic(err)
	}

	if *exe {
		if err := os.Chmod(*output, 0100); err != nil {
			panic(err)
		}
	}
}
