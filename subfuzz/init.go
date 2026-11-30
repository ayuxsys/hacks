package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"github.com/ayuxsys/pkg/request"
	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
)

var cfgDir = must.Eval(os.UserConfigDir())

var (
	stderrLogFile string
	input         string
	outputFile    string
	rateLimit     int
	envPath       = filepath.Join(cfgDir, "subfuzz", ".env")
	resolveOnly   bool
	resolversURL  string
	resolversFile = filepath.Join(cfgDir, "puredns", "resolvers.txt")
	silent        bool
)

func init() {
	pflag.StringVar(&stderrLogFile, "stderr", "",
		"log stderr of commands executed to file (default = stderr of subfuzz; use -s flag to discard)")
	pflag.StringVarP(&input, "input", "i", "",
		"input subdomains to fuzz (<file>|pg)")
	pflag.StringVarP(&envPath, "env", "e", envPath,
		"path to the env file to load")
	pflag.StringVarP(&outputFile, "output", "o", "",
		"path to the output file to write fuzzed subs into")
	pflag.IntVarP(&rateLimit, "rl", "l", 500,
		"limit total dns queries per second (0 = unlimited)")
	pflag.StringVarP(&resolversURL, "resolvers-url", "u", resolversURL,
		"URL to fetch DNS resolvers from (loads RESOLVERS_URL in .env if not set)")
	pflag.StringVarP(&resolversFile, "resolvers-file", "f", resolversFile,
		"path to save fetched DNS resolvers to and load DNS resolvers from")
	pflag.BoolVarP(&resolveOnly,
		"resolve", "r", false, "skip creating permutations with alterx and only resolve the input hosts instead")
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

	if err := godotenv.Load(envPath); err != nil {
		log.Warn.Printf("failed to load %q file: %v", envPath, err)
	}
}

// setupResolver fetches and write a list of resolvers to the provided path
func setupResolver() error {
	if resolversURL == "" {
		resolversURL = os.Getenv("RESOLVERS_URL")
	}

	if resolversURL != "" {
		return os.WriteFile(resolversFile, fetchLatestResolver(), 0644)
	}
	return nil
}

// fetchLatestResolver fetches a list of resolver from 'resolversURL' (resolvres must be seperated by newline)
func fetchLatestResolver() []byte {
	resp, err := request.SimpleGet(resolversURL)
	if err != nil {
		log.Err.Fatalf("error while fetching resolvers url: %v", err)
	}
	log.OK.Printf("fetched %d resolvers from %q", len(strings.Split(string(resp), "\n")), resolversURL)
	return resp
}
