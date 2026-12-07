package main

import (
	"io"
	"os"
	"strings"
	"time"

	"github.com/ayuxsys/hacks/notify/config"
	"github.com/ayuxsys/hacks/notify/log"
	"github.com/ayuxsys/hacks/notify/must"
	"github.com/ayuxsys/hacks/notify/notifier"
)

func init() {
	config.Setup()
}

func main() {
	c := &cmdi{}
	c.parseFlags()
	c.Run()
}

func (c *cmdi) Run() {
	notify := notifier.New(config.Load(c.cfgFile))
	notify.Files = strings.Split(c.notify.file, ",")
	notify.Msg = c.deferMsg()

	if c.notify.git {
		c.execute(notify.PushGit)
		return
	}

	c.execute(notify.Telegram)
}

func (c *cmdi) execute(work func() error) {
	if c.notify.interval != "" {
		duration := must.Eval(time.ParseDuration(c.notify.interval))
		for {
			if err := work(); err != nil {
				switch err {
				case notifier.GitError:
					log.Error.Println(err)
					continue
				default:
					log.Error.Fatal(err)
				}
			}
			log.Info.Println("next cycle scheduled after", duration)
			time.Sleep(duration)
		}
	} else {
		if err := work(); err != nil {
			log.Error.Fatal(err)
		}
	}
}

// deferMsg determines which input to use as the message for deferMsg.
// If input is piped and "-m" is an empty string, it reads from stdin
// and uses the piped input as the message.
func (c *cmdi) deferMsg() string {
	if c.notify.msg != "" {
		return c.notify.msg
	}
	if isPipedStdin() {
		return string(must.Eval(io.ReadAll(os.Stdin)))
	}
	return ""
}

func isPipedStdin() bool {
	fi := must.Eval(os.Stdin.Stat())
	return (fi.Mode() & os.ModeCharDevice) == 0
}
