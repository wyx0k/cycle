package main

import (
	"cycle/api"
	"cycle/config"
	"cycle/exchange"
	"cycle/models"
	"cycle/reactor"
	"cycle/view"
	"flag"

	"github.com/wyx0k/fkit"
	"github.com/wyx0k/fkit/log"
)

var confPath *string = flag.String("c", "./config.yaml", "指定配置文件")

func main() {
	flag.Parse()
	cfg := &config.Config{}
	app := fkit.NewApp[config.Config]("cycle", "1.0.0")
	app.ParseConfig(*confPath, cfg)
	app.Init(
		log.SimpleLog[config.Config],
		exchange.Init,
		models.Init,
		view.Init[config.Config],
		reactor.Init[config.Config],
		api.Init,
	)
	app.Start()
}
