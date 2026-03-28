package config

import (
	"github.com/wyx0k/fkit/log"
)

type DBConf struct {
	Driver string `yaml:"driver"` // sqlite, mysql, postgres
	DSN    string `yaml:"dsn"`
}

type SourceConf struct {
	FsSourceDirs  []string `yaml:"fs_source_dirs"`
	PromGroupSize int      `yaml:"prom_group_size"` // rules per goroutine per tick, default 5
}

type ApiConf struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"` // debug, release, test
}

type AlertConf struct {
	TriggerMin  int      `yaml:"trigger_min"`  // minutes of continuous presence before alert fires, default 5
	RecoverMin  int      `yaml:"recover_min"`  // minutes of continuous absence before alert recovers, default 5
	PathPrefix  []string `yaml:"path_prefix"`  // view path prefixes to watch, "*" = all
	Sources     []string `yaml:"sources"`      // source names to observe: exact, "foo*" prefix, "*" all
}

type Config struct {
	Log    log.LogConf `yaml:"log"`
	DB     DBConf      `yaml:"db"`
	Source SourceConf  `yaml:"source"`
	Api    ApiConf     `yaml:"api"`
	Alert  AlertConf   `yaml:"alert"`
}

func (c Config) LogConf() log.LogConf { return c.Log }
