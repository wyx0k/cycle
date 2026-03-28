package source

import (
	"os"
	"path/filepath"
	"strings"

	"cycle/view"

	"github.com/fsnotify/fsnotify"
	"github.com/wyx0k/fkit"
	"github.com/wyx0k/fkit/log"
)

const fsSource = "fs"

type fsWatcher struct {
	dirs    []string
	watcher *fsnotify.Watcher
}

func (f *fsWatcher) viewPath(absPath string) string {
	for _, dir := range f.dirs {
		rel, err := filepath.Rel(dir, absPath)
		if err == nil && !strings.HasPrefix(rel, "..") {
			dirName := filepath.Base(dir)
			return "fs|" + dirName + "|" + strings.ReplaceAll(filepath.ToSlash(rel), "/", "|")
		}
	}
	return "fs|" + filepath.Base(absPath)
}

func (f *fsWatcher) upsertFile(absPath string) {
	view.GetView().Upsert(f.viewPath(absPath), fsSource, absPath, true)
}

func (f *fsWatcher) delFile(absPath string) {
	view.GetView().Del(f.viewPath(absPath), fsSource)
}

func (f *fsWatcher) scan() error {
	for _, dir := range f.dirs {
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return f.watcher.Add(path)
			}
			f.upsertFile(path)
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (f *fsWatcher) watch() {
	for {
		select {
		case event, ok := <-f.watcher.Events:
			if !ok {
				return
			}
			absPath := filepath.Clean(event.Name)
			switch {
			case event.Has(fsnotify.Create):
				info, err := os.Stat(absPath)
				if err != nil {
					break
				}
				if info.IsDir() {
					f.watcher.Add(absPath)
					filepath.Walk(absPath, func(p string, fi os.FileInfo, e error) error {
						if e != nil {
							log.Warnf("[fs_source] walk error: %v", e)
							return nil
						}
						if !fi.IsDir() {
							f.upsertFile(p)
						}
						return nil
					})
				} else {
					f.upsertFile(absPath)
				}
			case event.Has(fsnotify.Write):
				f.upsertFile(absPath)
			case event.Has(fsnotify.Remove), event.Has(fsnotify.Rename):
				f.delFile(absPath)
			}
		case err, ok := <-f.watcher.Errors:
			if !ok {
				return
			}
			log.Warnf("[fs_source] watcher error: %v", err)
		}
	}
}

// startFsSource starts watching dirs, does an initial scan, and returns a close func.
func startFsSource[T any](dirs []string, ctx *fkit.FkitContext[T]) (func() error, error) {
	cleaned := make([]string, len(dirs))
	for i, d := range dirs {
		cleaned[i] = filepath.Clean(d)
	}

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	f := &fsWatcher{dirs: cleaned, watcher: w}
	if err := f.scan(); err != nil {
		w.Close()
		return nil, err
	}

	ctx.SafeGo(f.watch, "fs_source")
	ctx.Logger().Infof("[source] fs watching %v", cleaned)
	return w.Close, nil
}
