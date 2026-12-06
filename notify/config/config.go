package config

import (
	"os"
	"path/filepath"

	"github.com/ayuxsys/hacks/notify/must"
)

var (
	BaseDir     = filepath.Join(must.Eval(os.UserConfigDir()), "notify")
	DefaultPath = BaseDir + "/config.yaml"
)

type Config struct {
	Notify NotifyCfg `yaml:"notify"`
}

type NotifyCfg struct {
	Telegram TelegramCfg `yaml:"telegram"`
	Git      GitCfg      `yaml:"git"`
}

type TelegramCfg struct {
	Enabled  bool   `yaml:"enabled"`
	BotToken string `yaml:"bot_token"`
	ChatID   int64  `yaml:"chat_id"`
}

type GitCfg struct {
	Remote string `yaml:"remote"`

	Commit struct {
		Author string `yaml:"author"`
		Email  string `yaml:"email"`
	} `yaml:"commit"`

	BasicAuth struct {
		UserName string `yaml:"username"`
		Password string `yaml:"password"`
	} `yaml:"basic_auth"`
}
