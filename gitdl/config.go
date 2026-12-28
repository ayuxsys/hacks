package main

import (
	"os"

	"github.com/goccy/go-yaml"
)

type Config struct {
	Token struct {
		Github   string `yaml:"github"`
		Codeberg string `yaml:"codeberg"`
	} `yaml:"token"`
}

func LoadCfg(path string) Config {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		panic(err)
	}

	return cfg
}
