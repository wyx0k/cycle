package api

import (
	"context"
	v1 "cycle/api/v1"
	"cycle/config"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/wyx0k/fkit"
	"github.com/wyx0k/fkit/log"
)

func Init(ctx *fkit.FkitContext[config.Config]) (fkit.CloseHook[config.Config], error) {
	cfg := ctx.Conf()
	if cfg.Api.Mode != "" {
		gin.SetMode(cfg.Api.Mode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(cors.Default())

	v1Group := r.Group("/api/v1")
	v1.Router(v1Group)

	port := cfg.Api.Port
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{Addr: ":" + port, Handler: r}

	go func() {
		log.Infof("[api] listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Errorf("[api] server error: %v", err)
		}
	}()

	return func(_ *fkit.FkitContext[config.Config], _ int) error {
		return srv.Shutdown(context.Background())
	}, nil
}
