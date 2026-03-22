# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

Go module `cycle` (Go 1.25). Uses fkit framework (`github.com/wyx0k/fkit v0.0.3`).

## Commands

```bash
# Build
go build ./...

# Test
go test ./...

# Run a single test
go test ./path/to/package -run TestName

# Lint (if golangci-lint is installed)
golangci-lint run

# Format
gofmt -w .
```

## Structure

All packages are top-level (no `internal/`):

- `cmd/cycle/` — main entry point
- `config/` — app config struct, implements `fkit` config interface
- `models/` — gorm structs + DB init + repo functions
- `models/types.go` — shared gorm-compatible types (`StringArr`, `Selector`)
- `exchange/` — in-memory message bus (singleton)
- `view/` — in-memory view tree (singleton)
- `source/` — data sources (fs, prom); subpackages under `source/` for complex sources
- `service/` — business logic layer between API and models
- `api/v1/` — gin HTTP handlers

## Development Patterns

### Package conventions
- No `internal/` packages — all packages live at the module root
- Each package exposes a singleton via `sync.OnceValue`: e.g. `GetExchange()`, `GetView()`
- Each package that needs lifecycle management exposes an `Init` fkit hook registered in `main.go`
- Complex sources get their own subpackage under `source/` (e.g. `source/prom/`)

### fkit integration
Every package that needs app lifecycle hooks follows this pattern:

```go
// Simple hook (no parameters)
func Init[T any](ctx *fkit.FkitContext[T]) (fkit.CloseHook[T], error) {
    // setup ...
    return func(_ *fkit.FkitContext[T], _ int) error {
        // teardown ...
        return nil
    }, nil
}

// Parameterised hook (e.g. needs DB)
func Init[T any](dep SomeType) fkit.InitHook[T] {
    return func(ctx *fkit.FkitContext[T]) (fkit.CloseHook[T], error) {
        // setup using dep ...
        return nil, nil
    }
}
```

Key `FkitContext` methods:
- `ctx.Ctx()` — `context.Context` (NOT `.Context()`)
- `ctx.Conf()` — `*T` config pointer
- `ctx.SafeGo(fn, name)` — named goroutine with panic recovery
- `ctx.Logger()` — structured logger

Register in `main.go`:
```go
app.Init(
    log.SimpleLog[config.Config],
    exchange.Init,
    models.Init,
    view.Init[config.Config],
    source.Init,
)
```

### Database (models package)
- All gorm model structs go in `models/`, one file per model (e.g. `view_node.go`)
- All DB operations for a model go in a `*_repo.go` file (e.g. `view_node_repo.go`)
- `models/db.go` owns the singleton `*gorm.DB`, the fkit `Init` hook, and the `migrate()` function
- **All new model AutoMigrate calls go in `migrate()` in `db.go`** — never call AutoMigrate elsewhere
- Model files implement `TableName() string` to set explicit table names (prefix `t_`)
- Always set `LastUpdate = time.Now()` in Create and Update repo functions

Example model:
```go
type MyModel struct {
    ID         uint      `gorm:"primaryKey;autoIncrement"`
    Name       string    `gorm:"not null"`
    LastUpdate time.Time `gorm:"not null"`
}
func (MyModel) TableName() string { return "t_mymodel" }
```

Adding a new model checklist:
1. Create `models/mymodel.go` with the struct
2. Create `models/mymodel_repo.go` with CRUD functions using `DB()`
3. Add `&MyModel{}` to `migrate()` in `models/db.go`

### Custom gorm types (`models/types.go`)

**`StringArr`** — `[]string` stored as JSON text in DB, serialises as `[]` when nil:
```go
Tags StringArr `gorm:"not null;default:'[]';type:text"`
```

**`Selector`** — `[][]string` stored as JSON text; outer = OR, inner = AND terms.
Defaults to `[["*"]]` (match-all) when empty or invalid:
```go
Selector Selector `gorm:"not null;default:'[[\"*\"]]';type:text"`
```
Term syntax: `*` = all, `foo` = exact, `foo*` = prefix.

### API layer (api/v1/)
- Register handlers in `api/v1/router.go` via `registerXxx(r)`
- Use `resp.Success(data)` / `resp.Fail(code, msg)` for all responses
- Parse `:id` params with `strconv.ParseUint(c.Param("id"), 10, 64)`
- Service mutations that affect running sources must call the source's Notify function

### Service layer (service/)
- Thin layer between API and models
- Responsible for calling side-effect notifications after model mutations
- Uses `service.GetService()` singleton

### exchange package
- Singleton message bus: `exchange.GetExchange()`
- Publish: `exchange.GetExchange().Publish(topic, data)`
- Subscribe: `exchange.GetExchange().Subscribe(topic, func(msg *exchange.Msg) {})`
- Slow consumer threshold: 2000 queued messages triggers a warning log

### view package
- Singleton view tree: `view.GetView()`
- Path separator is `|` (leading/trailing `|` ignored)
- Each node can hold data from multiple sources independently
- Every mutation publishes to exchange topic `"view"` with `*view.ViewMsg`
- DB persistence is handled by calling `models` repo functions directly — view has no gorm dependency
- `Upsert(path, source, data, temp bool)` — temp=true skips DB persistence

### source/prom subpackage
- Config (PromSource, PromRule) stored in DB, managed via API
- Rules are independent of sources; binding via `Selector` on PromSource
- `prom.Start(ctx, groupSize)` — called from `source.Init`
- `prom.NotifySourceChanged(id)` / `prom.NotifyRuleChanged()` — called from service layer after mutations
- `prom.StartOne(id, ctx)` — start a single new source at runtime
- Rules split into groups of N (config: `source.prom_group_size`, default 5), each group runs concurrently per tick
- Reload is incremental: unchanged rule groups are not replaced

## Skills

Project-specific skills are in `.claude/skills/`:
- `cycle-new-model` — add a gorm model (model + repo + migrate)
- `cycle-new-source` — add a data source (simple or config/execution separated)
- `cycle-new-api` — add a REST resource (service + handlers + router)
