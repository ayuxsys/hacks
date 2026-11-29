package main

import "github.com/spf13/pflag"

var (
	stderrLogFile string
	input         string
	outputFile    string
	rateLimit     int
	resolversURL  string
	envPath       string
)

func init() {
	pflag.StringVar(&stderrLogFile, "stderr", "", "log stderr of commands executed to file (default = stderr of subfuzz)")
	pflag.StringVarP(&input, "input", "i", "", "input subdomains to fuzz (<file>|pg)")
	pflag.StringVarP(&outputFile, "output", "o", "", "path to the output file to write fuzzed subs into")
	pflag.IntVarP(&rateLimit, "rl", "l", 1000, "limit total dns queries per second (0 = unlimited)")
	pflag.StringVarP(&resolversURL, "resolvers-url", "r", "https://raw.githubusercontent.com/trickest/resolvers/refs/heads/main/resolvers-trusted.txt", "url hosting dns resolvers")
	pflag.Parse()
}
