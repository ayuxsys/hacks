package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/ayuxsys/pkg/must"
	"github.com/spf13/pflag"
)

var _cfgDir = must.Eval(os.UserConfigDir())

var (
	stderrLogFile     string
	input             string
	outputFile        string
	rateLimit         int
	cfgPath           = filepath.Join(_cfgDir, "subfuzz", "config.toml")
	resumeFile        string
	resolveOnly       bool
	resolversURL      string
	resolversFile     = filepath.Join(_cfgDir, "puredns", "resolvers.txt")
	resubWordlistMode string
	silent            bool
)

func parseFlags() {
	pflag.StringVar(&stderrLogFile, "stderr", "",
		"log stderr of commands executed to file (default = stderr of subfuzz; use -s flag to discard)")
	pflag.StringVarP(&input, "input", "i", "",
		"input subdomains to fuzz (<file>|pg)")
	pflag.StringVarP(&cfgPath, "config", "c", cfgPath,
		"path to the toml config file to use")
	pflag.StringVarP(&outputFile, "output", "o", "",
		"path to the output file to write fuzzed subs into")
	pflag.StringVar(&resubWordlistMode, "rw", resubWordlistMode,
		"wordlist mode to use for resub while creating perms (see resub -h)")
	pflag.IntVarP(&rateLimit, "rl", "l", 500,
		"limit total dns queries per second (0 = unlimited)")
	pflag.StringVarP(&resolversURL, "resolvers-url", "u", resolversURL,
		"URL to fetch DNS resolvers from (loads RESOLVERS_URL in .env if not set)")
	pflag.StringVarP(&resolversFile, "resolvers-file", "f", resolversFile,
		"path to save fetched DNS resolvers to and load DNS resolvers from")
	pflag.BoolVarP(&resolveOnly,
		"resolve", "r", false, "skip creating permutations with alterx and only resolve the input hosts instead")
	pflag.StringVarP(&resumeFile, "resume", "p", "",
		"Path to the resume file to use for continuining from a previous postgres scan")
	pflag.BoolVarP(&silent,
		"silent", "s", false, "run in silent mode")
	showVersion := pflag.BoolP("version", "v", false, "show version and exit")

	pflag.Parse()

	if *showVersion {
		var version string
		if info, ok := debug.ReadBuildInfo(); ok {
			version = info.Main.Version
		}

		fmt.Fprint(os.Stderr, version)
		os.Exit(0)
	}
}
