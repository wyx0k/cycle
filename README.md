# Cycle

[English](README.en.md) | 中文

Cycle 是一个以**事件响应**为核心的数据聚合与自动化框架。它将多种数据源的实时数据统一汇入一棵内存视图树，任何数据变更都会触发事件，注册的 Reactor 可以订阅这些事件并执行自定义逻辑，从而构建出数据驱动的自动化流程。

## 核心概念

```
数据源 (Source)
    │  采集数据，写入视图树
    ▼
视图树 (View Tree)
    │  数据变更发布事件
    ▼
消息总线 (Exchange)
    │  扇出到所有订阅者
    ▼
响应器 (Reactor)
    │  匹配路径 + 来源，执行业务逻辑
    ▼
自定义动作 (Action)
```

### 视图树

视图树是 Cycle 的数据中枢。数据以路径（`|` 分隔）和来源（source）为键存储，支持多来源共存于同一节点。路径示例：`assets|192.168.1.1`。

### 数据源

内置数据源：

- **文件系统源**：监听指定目录，将 JSON 文件内容写入视图树
- **Prometheus 源**：定期执行 PromQL 查询，将指标数据写入视图树；支持标签映射路径、规则分组并发查询、选择器灵活绑定规则

### 响应器

Reactor 订阅视图树的变更事件，支持精确路径匹配、前缀匹配（`path/*`）和通配（`*`），以及按来源过滤。数据到达即触发，无需轮询。

## 快速开始

### 环境要求

- Go 1.25+

### 构建

```bash
git clone <repo>
cd cycle
go build ./cmd/cycle
```

### 配置

复制并编辑配置文件：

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
  prom_group_size: 5   # 每组并发查询的规则数，默认 5

api:
  port: "8080"
  mode: debug
```

支持的数据库驱动：`sqlite`、`postgres`。

### 运行

```bash
./cycle -c config.yaml
```

## 项目结构

```
cmd/cycle/      主入口
config/         配置结构体
models/         数据库模型与仓库层
exchange/       内存消息总线
view/           视图树（内存 + 持久化）
source/         数据源
  prom/         Prometheus 数据源子包
reactor/        事件响应调度器
service/        业务逻辑层
api/            HTTP API
```

## 开发

```bash
# 构建
go build ./...

# 测试
go test ./...

# 格式化
gofmt -w .
```

## License

MIT
