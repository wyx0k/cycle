package config

import (
	"github.com/wyx0k/fkit/log"
)

type DBConf struct {
	Driver string `yaml:"driver"` // sqlite, mysql, postgres
	DSN    string `yaml:"dsn"`
}

type SourceConf struct {
	FsSourceDirs []string `yaml:"fs_source_dirs"`
}

type ApiConf struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"` // debug, release, test
}

type Config struct {
	Log    log.LogConf `yaml:"log"`
	DB     DBConf      `yaml:"db"`
	Source SourceConf  `yaml:"source"`
	Api    ApiConf     `yaml:"api"`
}

func (c Config) LogConf() log.LogConf { return c.Log }
