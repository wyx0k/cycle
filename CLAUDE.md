# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

Go module `cycle` (Go 1.24.5). Uses fkit framework (`github.com/wyx0k/fkit`).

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
- `exchange/` — in-memory message bus (singleton)
- `view/` — in-memory view tree (singleton)

## Development Patterns

### Package conventions
- No `internal/` packages — all packages live at the module root
- Each package exposes a singleton via `sync.OnceValue`: e.g. `GetExchange()`, `GetView()`
- Each package that needs lifecycle management exposes an `Init` fkit hook registered in `main.go`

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

Register in `main.go`:
```go
app.Init(
    log.SimpleLog[config.Config],
    exchange.Init,
    models.Init,
    view.Init[config.Config],
)
```

### Database (models package)
- All gorm model structs go in `models/`, one file per model (e.g. `view_node.go`)
- All DB operations for a model go in a `*_repo.go` file (e.g. `view_node_repo.go`)
- `models/db.go` owns the singleton `*gorm.DB`, the fkit `Init` hook, and the `migrate()` function
- **All new model AutoMigrate calls go in `migrate()` in `db.go`** — never call AutoMigrate elsewhere
- Model files implement `TableName() string` to set explicit table names (prefix `t_`)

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

### exchange package
- Singleton message bus: `exchange.GetExchange()`
- Publish: `exchange.GetExchange().Publish(topic, data)`
- Subscribe: `exchange.GetExchange().Subscribe(topic, func(msg *exchange.Msg) {})`
- Slow consumer threshold: 2000 queued messages triggers a warning log

### view package
- Singleton view tree: `view.GetView()`
- Path separator is `/`, leading/trailing slashes ignored
- Each node can hold data from multiple sources independently
- Every mutation publishes to exchange topic `"view"` with `*view.ViewMsg`
- DB persistence is handled by calling `models` repo functions directly — view has no gorm dependency
