package main

import (
	"os"
	"path/filepath"

	"github.com/ayuxsys/pkg/must"
	"github.com/spf13/pflag"
)

var (
	stderrLogFile string
	input         string
	outputFile    string
	rateLimit     int
	resolversURL  string
	envPath       = filepath.Join(must.Eval(os.UserConfigDir()), "subfuzz", ".env")
	silent        bool
)

func init() {
	pflag.StringVar(&stderrLogFile, "stderr", "", "log stderr of commands executed to file (default = stderr of subfuzz)")
	pflag.StringVarP(&input, "input", "i", "", "input subdomains to fuzz (<file>|pg)")
	pflag.StringVarP(&envPath, "env", "e", envPath, "path to the env file to load")
	pflag.StringVarP(&outputFile, "output", "o", "", "path to the output file to write fuzzed subs into")
	pflag.IntVarP(&rateLimit, "rl", "l", 500, "limit total dns queries per second (0 = unlimited)")
	pflag.StringVarP(&resolversURL, "resolvers-url", "r", "https://raw.githubusercontent.com/trickest/resolvers/refs/heads/main/resolvers-trusted.txt", "url hosting dns resolvers")
	pflag.BoolVarP(&silent, "silent", "s", false, "run in silent mode")
	pflag.Parse()
}
