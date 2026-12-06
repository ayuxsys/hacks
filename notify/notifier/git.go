package notifier

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/ayuxsys/hacks/notify/log"
)

var (
	GitError = errors.New("error while executing git cli")
)

func (n *Notify) PushGit() error {
	execGit := func(args ...string) error {
		cmd := exec.Command("git", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		log.Info.Println("running command", cmd.String())

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%w: %v", GitError, err)
		}

		return nil
	}

	gitAdd := func(files ...string) error {
		return execGit(append([]string{"add"}, files...)...)
	}

	if err := gitAdd(n.Files...); err != nil {
		return fmt.Errorf("'gitAdd': %v", err)
	}

	if n.Msg == "" {
		n.Msg = time.Now().Format("2006-01-02 15:04:05")
	}

	if err := execGit("commit", "-m", n.Msg); err != nil {
		return fmt.Errorf("commit error: %v", err)
	}

	return execGit("push")
}
