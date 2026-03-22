# Cycle

English | [中文](README.md)

Cycle is a data aggregation and automation framework built around **event-driven reaction**. It collects real-time data from multiple sources into a unified in-memory view tree. Every data change publishes an event, and registered Reactors subscribe to those events to execute custom logic — enabling data-driven automation pipelines without polling.

## Core Concepts

```
Source
    │  collects data, writes to view tree
    ▼
View Tree
    │  publishes change events
    ▼
Exchange (message bus)
    │  fans out to all subscribers
    ▼
Reactor
    │  matches path + source, executes logic
    ▼
Custom Action
```

### View Tree

The view tree is Cycle's data hub. Data is stored by path (`|`-separated segments) and source name, allowing multiple sources to coexist at the same node. Example path: `assets|192.168.1.1`.

### Sources

Built-in sources:

- **Filesystem source** — watches directories and writes JSON file contents into the view tree
- **Prometheus source** — periodically executes PromQL queries and writes metric data into the view tree; supports label-to-path mapping, concurrent rule group execution, and flexible selector-based rule binding

### Reactors

A Reactor subscribes to view tree change events. Matching supports exact paths, prefix wildcards (`path/*`), and catch-all (`*`), with optional source filtering. Reactions fire on data arrival — no polling required.

## Getting Started

### Requirements

- Go 1.25+

### Build

```bash
git clone <repo>
cd cycle
go build ./cmd/cycle
```

### Configuration

Copy and edit the example config:

```bash
cp config.example.yaml config.yaml
```

```yaml
log:
  log_level: info
  path: ./logs

db:
  driver: sqlite
  dsn: ./cycle.db

source:
  fs_source_dirs:
    - ./data
  prom_group_size: 5   # rules per concurrent group per tick, default 5

api:
  port: "8080"
  mode: debug
```

Supported database drivers: `sqlite`, `postgres`.

### Run

```bash
./cycle -c config.yaml
```

## Project Structure

```
cmd/cycle/      application entry point
config/         configuration structs
models/         database models and repository layer
exchange/       in-memory message bus
view/           view tree (in-memory + persistent)
source/         data sources
  prom/         Prometheus source subpackage
reactor/        event dispatch and reactor management
service/        business logic layer
api/            HTTP API
```

## Development

```bash
# Build
go build ./...

# Test
go test ./...

# Format
gofmt -w .
```

## License

MIT
