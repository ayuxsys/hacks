package main

import "github.com/spf13/pflag"

type cmdi struct {
	repo   string
	dir    string
	output output
}

type output struct {
	json bool
}

func (c *cmdi) parseFlags() {
	pflag.StringVarP(&c.repo, "repo-url", "r", "", "single repository url to scan")
	pflag.StringVarP(&c.dir, "dir", "d", "", "directory containing git repository to scan")
	pflag.BoolVarP(&c.output.json, "json", "j", false, "enable jsonl output")
	pflag.Parse()
}
