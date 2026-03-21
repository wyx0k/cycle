package service

import (
	"cycle/config"
	"sync"

	"github.com/wyx0k/fkit"
)

type Service struct{}

var GetService = sync.OnceValue(func() *Service {
	return &Service{}
})

func Init(ctx *fkit.FkitContext[config.Config]) (fkit.CloseHook[config.Config], error) {
	ctx.Logger().Infof("[service] initialized")
	return nil, nil
}
