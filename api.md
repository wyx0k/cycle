# Cycle API 文档

基础路径: `/api/v1`

所有响应格式:

```json
{
  "code": 0,
  "msg": "success",
  "data": ...
}
```

错误时 `code` 非 0，`msg` 为错误信息。

---

## Source 数据推送

### POST /api/v1/source/data

向视图树写入数据。

查询参数:
- `path` (必填) — 视图路径
- `source` (必填) — 数据源名称
- `is_temp` — 是否临时数据（不持久化），默认 false

请求体:

```json
{
  "data": <any>
}
```

### DELETE /api/v1/source/data

删除视图树中指定路径的数据源。

查询参数:
- `path` (必填) — 视图路径
- `source` (必填) — 数据源名称

---

## View 查询

### GET /api/v1/view

查询视图树节点。

查询参数:
- `path` — 视图路径
- `show_source` — `"true"` 时展示各数据源详情

成功返回视图节点数据；路径不存在返回 404。

### GET /api/v1/view/version

查询视图树的当前版本号。

- `data_version`：任何 Upsert/Del 都会更新，unix 时间戳（秒）
- `struct_version`：仅当路径结构发生变化时更新（新建节点或节点被 prune）

返回示例:

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "data_version": 1711612800,
    "struct_version": 1711612700
  }
}
```

无变更时两个字段均返回 0。

---

## Prometheus Source 管理

### GET /api/v1/prom/sources

列出所有 Prometheus 数据源。

### POST /api/v1/prom/sources

创建 Prometheus 数据源。

请求体:

```json
{
  "name": "string",
  "url": "string",
  "interval": "30s",
  "label_as_path": "string",
  "view_prefix": "string",
  "selector": [["*"]],
  "enabled": true
}
```

### PUT /api/v1/prom/sources/:id

更新指定 Prometheus 数据源，请求体同创建。

### DELETE /api/v1/prom/sources/:id

删除指定 Prometheus 数据源。

---

## Prometheus Rule 管理

### GET /api/v1/prom/rules

列出所有 Prometheus 查询规则。

### POST /api/v1/prom/rules

创建 Prometheus 查询规则。

请求体:

```json
{
  "name": "string",
  "expr": "string",
  "labels": ["string"],
  "enabled": true
}
```

### PUT /api/v1/prom/rules/:id

更新指定规则，请求体同创建。

### DELETE /api/v1/prom/rules/:id

删除指定规则。

---

## Alert 告警

### GET /api/v1/alerts

列出当前所有活跃告警。

返回示例:

```json
{
  "code": 0,
  "msg": "success",
  "data": [
    {
      "alert_id": "string",
      "path": "string",
      "source": "string",
      "message": "string",
      "target_data": <any>,
      "first_seen": "2006-01-02T15:04:05Z",
      "alert_time": "2006-01-02T15:04:05Z"
    }
  ]
}
```

未配置告警时返回空数组。
