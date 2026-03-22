package source

import (
	"cycle/config"
	"cycle/source/prom"

	"github.com/wyx0k/fkit"
)

// Init is the fkit InitHook for the source package.
func Init(ctx *fkit.FkitContext[config.Config]) (fkit.CloseHook[config.Config], error) {
	c := ctx.Conf()

	var closeFn func() error
	if len(c.Source.FsSourceDirs) > 0 {
		fn, err := startFsSource(c.Source.FsSourceDirs, ctx)
		if err != nil {
			return nil, err
		}
		closeFn = fn
	}

	if err := prom.Start(ctx, c.Source.PromGroupSize); err != nil {
		return nil, err
	}

	return func(_ *fkit.FkitContext[config.Config], _ int) error {
		if closeFn == nil {
			return nil
		}
		return closeFn()
	}, nil
}
