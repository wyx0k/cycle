package source

import (
	"cycle/config"

	"github.com/wyx0k/fkit"
)

// Init is the fkit InitHook for the source package.
func Init(ctx *fkit.FkitContext[config.Config]) (fkit.CloseHook[config.Config], error) {
	c := ctx.Conf()
	dirs := c.Source.FsSourceDirs
	if len(dirs) == 0 {
		return nil, nil
	}

	closeFn, err := startFsSource(dirs, ctx)
	if err != nil {
		return nil, err
	}

	return func(_ *fkit.FkitContext[config.Config], _ int) error {
		return closeFn()
	}, nil
}
