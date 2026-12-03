package main

import (
	"os"

	lf "log"

	"github.com/ayuxsys/pkg/log"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/must"
)

func main() {
	parseFlags()
	preRunMain()

	cfg, err := Load(cfgPath)
	if err != nil {
		log.Warn.Printf("failed to load config: %v", err)
	}
	applyCfgDefault(cfg)

	if input == "pg" {
		scanDatabase(cfg)
		return
	}

	var inputSubs []string
	if isPipedStdin() {
		inputSubs = file.MustToSlice(os.Stdin)
	} else if input != "" {
		inputSubs = file.MustPathToSlice(input)
	}
	if err := subFuzz(inputSubs, outputFile); err != nil {
		log.Err.Fatalf("'subfuzz': %v", err)
	}
}

func applyCfgDefault(cfg Config) {
	if resolversURL == "" {
		resolversURL = cfg.App.ResolverURL
	}
	if resubWordlistMode == "" {
		resubWordlistMode = cfg.App.ResubWD
	}
}

func preRunMain() {
	log.SetFlags(0)
	log.Err.SetFlags(lf.Lshortfile)
	if silent {
		log.Disable()
	}
}

func isPipedStdin() bool {
	fi := must.Eval(os.Stdin.Stat())
	return (fi.Mode() & os.ModeCharDevice) == 0
}
