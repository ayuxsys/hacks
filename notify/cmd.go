package main

import (
	"github.com/ayuxsys/hacks/notify/config"
	"github.com/spf13/pflag"
)

type cmdi struct {
	notify  notifyOpts
	cfgFile string
}

type notifyOpts struct {
	file     string
	interval string
	msg      string
	git      bool
}

func (c *cmdi) parseFlags() {
	pflag.StringVarP(&c.notify.file, "files", "f", "", "path to the comma seperated files (file1,file2)")
	pflag.StringVarP(&c.cfgFile, "config", "c", config.DefaultPath, "path to the config file to use")
	pflag.StringVarP(&c.notify.interval, "interval", "i", "", "time duration interval at which keep sending the message (e.g. 1m,1s,1h)")
	pflag.BoolVarP(&c.notify.git, "git", "g", false, "push to the github repo")
	pflag.StringVarP(&c.notify.msg, "msg", "m", "", "short msg to send (len < 4096 for telegram and acts as commit msg for git)")
	pflag.Usage = func() {
		println("Usage: notify [flags]")
		pflag.PrintDefaults()
	}
	pflag.Parse()
}
