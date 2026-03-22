---
name: cycle-new-source
description: Add a new data source to the cycle project. Use when the user wants to implement a new source that pushes data into the view tree. Covers the source package conventions, view upsert pattern, and fkit lifecycle integration.
---

# Add a new data source to cycle

A source is a package (or subpackage under `source/`) that polls or watches external data and writes results into the view tree via `view.GetView().Upsert(...)`.

## View tree conventions

- Path separator: `|` (not `/`)
- Source name: a short constant string identifying the source, e.g. `"prom"`, `"fs"`
- Temp flag `true` = skip DB persistence (use for high-frequency updates)
- Data stored per `(path, source)` pair — multiple sources can coexist at the same path

```go
view.GetView().Upsert(path, sourceName, data, true)  // temp (no DB)
view.GetView().Upsert(path, sourceName, data, false) // persisted
```

Read back:
```go
raw, ok := view.GetView().Get(path, sourceName)
if ok {
    data, _ := raw.(*MyData)
}
```

## fkit lifecycle integration

Every source is wired through `source/source.go` `Init`:

```go
func Init(ctx *fkit.FkitContext[config.Config]) (fkit.CloseHook[config.Config], error) {
    // start your source here
    if err := mysource.Start(ctx); err != nil {
        return nil, err
    }
    return nil, nil
}
```

fkit context API:
- `ctx.Ctx()` — `context.Context` for goroutine cancellation
- `ctx.Conf()` — `*config.Config`
- `ctx.SafeGo(fn, name)` — named goroutine with panic recovery
- `ctx.Logger()` — structured logger

## Simple polling source pattern

```go
package mysource

import (
    "context"
    "time"
    "cycle/view"
    "github.com/wyx0k/fkit"
)

const sourceName = "mysource"

func Start[T any](ctx *fkit.FkitContext[T]) error {
    runCtx := ctx.Ctx()
    ctx.SafeGo(func() {
        ticker := time.NewTicker(30 * time.Second)
        defer ticker.Stop()
        tick(runCtx)
        for {
            select {
            case <-ticker.C:
                tick(runCtx)
            case <-runCtx.Done():
                return
            }
        }
    }, "mysource")
    return nil
}

func tick(ctx context.Context) {
    // fetch data ...
    view.GetView().Upsert("some|path", sourceName, data, true)
}
```

## Complex source with config/execution separation (prom pattern)

When a source has DB-driven config that can change at runtime, separate config from execution:

### Manager (singleton)
```go
var globalManager *Manager

func Start[T any](ctx *fkit.FkitContext[T], ...) error {
    m := &Manager{workers: make(map[uint]*worker)}
    globalManager = m
    // load config from DB, start workers
    return nil
}

// Called by service layer after config changes
func NotifyConfigChanged(id uint) { globalManager.handleChanged(id) }
func NotifyRuleChanged()          { /* signal all workers */ }
```

### Worker (one per config entity)
```go
type worker struct {
    cfg      models.MyConfig
    reloadCh chan struct{} // buffered 1, non-blocking signal
}

func (w *worker) triggerReload() {
    select {
    case w.reloadCh <- struct{}{}:
    default: // already pending, skip
    }
}

func (w *worker) run(ctx context.Context, interval time.Duration) {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()
    w.reload()
    w.tick(ctx)
    for {
        select {
        case <-ticker.C:    w.tick(ctx)
        case <-w.reloadCh:  w.reload()
        case <-ctx.Done():  return
        }
    }
}
```

### Incremental reload
Only update what changed — compare a stable key (e.g. content hash or expr string):
```go
func (w *worker) reload(newItems []Item) {
    oldKeys := keySet(w.items)
    newKeys := keySet(newItems)
    if reflect.DeepEqual(oldKeys, newKeys) {
        return // nothing changed
    }
    w.mu.Lock()
    w.items = newItems
    w.mu.Unlock()
}
```

### Concurrent group execution
Split items into groups of N, run each group in a goroutine:
```go
func (w *worker) tick(ctx context.Context) {
    w.mu.RLock()
    groups := w.groups
    w.mu.RUnlock()

    var wg sync.WaitGroup
    for _, group := range groups {
        wg.Add(1)
        go func(g []Item) {
            defer wg.Done()
            execGroup(ctx, g)
        }(group)
    }
    wg.Wait()
}
```

## Config additions

Add source config to `config/config.go` `SourceConf`:
```go
type SourceConf struct {
    FsSourceDirs  []string `yaml:"fs_source_dirs"`
    PromGroupSize int      `yaml:"prom_group_size"`
    // add your config here
}
```

## Service layer notification pattern

After any model mutation that affects a running source, notify the manager:
```go
func (s *Service) UpdateMyConfig(cfg *models.MyConfig) error {
    if err := models.UpdateMyConfig(cfg); err != nil {
        return err
    }
    mysource.NotifyConfigChanged(cfg.ID)
    return nil
}
```

## Verify

```bash
go build ./...
```
