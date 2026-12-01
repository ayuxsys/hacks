package main

import (
	"github.com/BurntSushi/toml"
)

type Config struct {
	App      AppConfig      `toml:"app"`
	Database DatabaseConfig `toml:"database"`
}

type AppConfig struct {
	Alterx      bool   `toml:"alterx"`
	Resub       bool   `toml:"resub"`
	ResubWD     string `toml:"resub_wordlist"`
	ResolverURL string `toml:"resolver_url"`
}

type DatabaseConfig struct {
	URL string `toml:"url"`
}

func Load(path string) (Config, error) {
	var cfg Config
	_, err := toml.DecodeFile(path, &cfg)

	return cfg, err
}
