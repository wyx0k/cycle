# CLAUDE.FKIT.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## About fkit

`github.com/wyx0k/fkit` is a lightweight Go framework for application lifecycle management. It provides config loading, logging, and graceful startup/shutdown via a generic, hook-based API.

## Typical Usage Pattern

```go
type Config struct {
    Log log.LogConf `yaml:"log"`
    // your fields...
}

// Implement LogConfHolder to use log.SimpleLog
func (c Config) LogConf() log.LogConf { return c.Log }

func main() {
    cfg := &Config{}
    app := fkit.NewApp[Config]("myapp", "1.0.0")
    app.ParseConfig("config.yaml", cfg)   // registers as init hook
    app.Init(log.SimpleLog[Config])        // file+stdout logging with rotation
    app.Init(func(ctx *fkit.FkitContext[Config]) (fkit.CloseHook[Config], error) {
        // initialization logic, e.g. connect DB
        db := connectDB(ctx.Conf().DSN)
        // return a close hook (or nil)
        return func(ctx *fkit.FkitContext[Config], code int) error {
            return db.Close()
        }, nil
    })
    app.Start() // blocks until SIGINT/SIGTERM/SIGQUIT
}
```

## Key API

**App creation & config:**
- `fkit.NewApp[T](name, version)` — create app; `T` is your config struct
- `app.ParseConfig(path, &cfg)` — load YAML/TOML config via Viper (registered as init hook)
- `app.ParseConfigWithDecrypt(path, &cfg, decryptFn)` — same + post-load decryption
- `app.WithConfig(&cfg)` — use an already-populated config struct

**Hooks:**
- `app.Init(hooks...)` — register `InitHook[T]`: `func(ctx) (CloseHook[T], error)`
  - Init hooks run in registration order; return a `CloseHook` (or `nil`) for cleanup
  - Close hooks run in **reverse** order on shutdown
- `app.Reload(fn)` — called on `SIGHUP`
- `app.InitPanic(fn)` — top-level panic handler, returns exit code

**Starting:**
- `app.Start()` — blocking; exits on `SIGINT`/`SIGTERM`/`SIGQUIT`
- `app.StartAsJob(fn)` — runs `fn` in a goroutine, exits when it returns
- `app.AsyncStart()` — returns `(context.Context, cancelFunc)` for test/embed use

**Inside hooks, via `ctx *FkitContext[T]`:**
- `ctx.Conf()` — pointer to your config struct (available after `ParseConfig` hook runs)
- `ctx.Logger()` — app logger (`Debug/Info/Warn/Error/Fatal` + `f` variants)
- `ctx.Ctx()` — underlying `context.Context` (**use `.Ctx()`, NOT `.Context()`**)
- `ctx.Set(key, val)` / `ctx.Get(key)` — arbitrary value store across hooks
- `ctx.Exit(msg)` — trigger graceful shutdown from within the app
- `ctx.SafeGo(fn, name ...string)` — launch named goroutine with panic recovery + logging
- `ctx.GoWithPanicHook(fn, hook)` — launch goroutine; hook can return `true` to restart

**Logging (`github.com/wyx0k/fkit/log`):**
- Use `log.SimpleLog[T]` as an init hook — writes to stdout + rotating file `<path>/<appname>.log`
- Config struct must implement `LogConfHolder`: `LogConf() log.LogConf`
- `log.LogConf` fields: `log_level` (debug/info/warn/error/fatal), `path`, `max_size`, `max_age`, `max_backups`, `compress`
- Package-level functions `log.Info()`, `log.Infof()`, `log.Warnf()`, etc. work after `SimpleLog` init hook runs

## Hook Registration Order Matters

`ParseConfig` must be registered before any hook that reads `ctx.Conf()`. `log.SimpleLog` should come after `ParseConfig` since it reads log config from `ctx.Conf()`.

```go
app.ParseConfig("config.yaml", cfg)  // 1st: load config
app.Init(log.SimpleLog[Config])       // 2nd: init logging (reads cfg.LogConf())
app.Init(myServiceInit)               // 3rd+: business logic
```

## Generic Hook Patterns

```go
// Simple hook — no external dependencies
func Init[T any](ctx *fkit.FkitContext[T]) (fkit.CloseHook[T], error) {
    // setup...
    return func(_ *fkit.FkitContext[T], _ int) error {
        // teardown...
        return nil
    }, nil
}

// Parameterised hook — needs a dependency (e.g. DB)
func Init[T any](dep SomeType) fkit.InitHook[T] {
    return func(ctx *fkit.FkitContext[T]) (fkit.CloseHook[T], error) {
        // use dep...
        return nil, nil
    }
}

// No teardown needed
func Init[T any](ctx *fkit.FkitContext[T]) (fkit.CloseHook[T], error) {
    // setup...
    return nil, nil
}
```

## Goroutine Pattern Inside Hooks

Use `ctx.SafeGo` for all background goroutines. Always pass `ctx.Ctx()` for cancellation:

```go
func Init[T any](ctx *fkit.FkitContext[T]) (fkit.CloseHook[T], error) {
    runCtx := ctx.Ctx() // capture before goroutine
    ctx.SafeGo(func() {
        ticker := time.NewTicker(30 * time.Second)
        defer ticker.Stop()
        for {
            select {
            case <-ticker.C:
                doWork()
            case <-runCtx.Done():
                return
            }
        }
    }, "my-worker")
    return nil, nil
}
```

**Important:** `ctx.Ctx()` not `ctx.Context()` — the method is `Ctx()`.

## Type Signatures Reference

```go
type InitHook[T any]  func(ctx *FkitContext[T]) (CloseHook[T], error)
type CloseHook[T any] func(ctx *FkitContext[T], code int) error
type ReloadHook[T any] func(ctx *FkitContext[T]) error
```

Generic functions (package-level, not methods) can be generic:
```go
func Start[T any](ctx *fkit.FkitContext[T]) error { ... }
```

Methods on structs **cannot** be generic in Go — use package-level generic functions instead:
```go
// WRONG: methods cannot have type parameters
func (m *Manager) addWorker[T any](ctx *fkit.FkitContext[T]) error { ... }

// CORRECT: package-level generic function
func addWorker[T any](m *Manager, ctx *fkit.FkitContext[T]) error { ... }
```
