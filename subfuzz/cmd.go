package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"github.com/ayuxsys/pkg/request"
	"github.com/spf13/pflag"
)

var cfgDir = must.Eval(os.UserConfigDir())

var (
	stderrLogFile string
	input         string
	outputFile    string
	rateLimit     int
	resolversURL  string
	envPath       = filepath.Join(cfgDir, "subfuzz", ".env")
	resolversFile = filepath.Join(cfgDir, "puredns", "resolvers.txt")
	fetchResolver bool
	silent        bool
)

func init() {
	pflag.StringVar(&stderrLogFile, "stderr", "", "log stderr of commands executed to file (default = stderr of subfuzz)")
	pflag.StringVarP(&input, "input", "i", "", "input subdomains to fuzz (<file>|pg)")
	pflag.StringVarP(&envPath, "env", "e", envPath, "path to the env file to load")
	pflag.StringVarP(&outputFile, "output", "o", "", "path to the output file to write fuzzed subs into")
	pflag.IntVarP(&rateLimit, "rl", "l", 500, "limit total dns queries per second (0 = unlimited)")

	pflag.StringVarP(&resolversURL, "resolvers-url", "u", "https://raw.githubusercontent.com/trickest/resolvers/refs/heads/main/resolvers-trusted.txt", "url hosting dns resolvers")
	pflag.StringVarP(&resolversFile, "resolvers-file", "r", resolversFile, "path to the resolvers file to use or download, save and then use")
	pflag.BoolVarP(&fetchResolver, "fetch-resolvers", "f", fetchResolver, "fetch latest resolver before enumerating (fetches each run in pg scan)")

	pflag.BoolVarP(&silent, "silent", "s", false, "run in silent mode")
	pflag.Parse()
}

// setupResolver fetches and write a list of resolvers to the provided path
func setupResolver() error {
	if fetchResolver {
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
