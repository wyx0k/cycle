package main

import (
	"cycle/api"
	"cycle/config"
	"cycle/exchange"
	"cycle/models"
	"cycle/reactor"
	"cycle/service"
	"cycle/source"
	"cycle/view"
	"flag"

	"github.com/go-viper/mapstructure/v2"
	"github.com/wyx0k/fkit"
	"github.com/wyx0k/fkit/log"
)

var confPath *string = flag.String("c", "./config.yaml", "指定配置文件")

func main() {
	flag.Parse()
	cfg := &config.Config{}
	app := fkit.NewApp[config.Config]("cycle", "1.0.0")
	yamlConfig := func(dc *mapstructure.DecoderConfig) { dc.TagName = "yaml" }
	app.ParseConfig(*confPath, cfg, yamlConfig)
	app.Init(
		log.SimpleLog[config.Config],
		exchange.Init,
		models.Init,
		view.Init[config.Config],
		reactor.Init[config.Config],
		source.Init,
		service.Init,
		api.Init,
	)
	app.Start()
}
