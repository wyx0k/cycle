---
name: cycle-new-api
description: Add a new REST API resource to the cycle project. Use when the user wants to expose a model or service via HTTP. Covers the gin handler pattern, service layer wiring, and router registration.
---

# Add a new API resource to cycle

## Layer structure

```
models/mymodel_repo.go   → DB operations
service/mymodel.go       → business logic, calls repo + notifies side effects
api/v1/mymodel.go        → gin handlers, calls service
api/v1/router.go         → register with registerMyModel(r)
```

## Step 1 — Service layer (`service/mymodel.go`)

```go
package service

import "cycle/models"

func (s *Service) ListMyModels() ([]models.MyModel, error) {
    return models.ListMyModels()
}

func (s *Service) CreateMyModel(m *models.MyModel) error {
    return models.CreateMyModel(m)
}

func (s *Service) UpdateMyModel(m *models.MyModel) error {
    return models.UpdateMyModel(m)
}

func (s *Service) DeleteMyModel(id uint) error {
    return models.DeleteMyModel(id)
}
```

If mutations have side effects (e.g. notifying a running source), add them here:
```go
func (s *Service) UpdateMyModel(m *models.MyModel) error {
    if err := models.UpdateMyModel(m); err != nil {
        return err
    }
    mysource.NotifyConfigChanged(m.ID) // side effect
    return nil
}
```

## Step 2 — Handlers (`api/v1/mymodel.go`)

```go
package v1

import (
    "net/http"
    "strconv"

    "cycle/api/resp"
    "cycle/models"
    "cycle/service"

    "github.com/gin-gonic/gin"
)

func registerMyModel(r *gin.RouterGroup) {
    g := r.Group("/mymodels")
    g.GET("", handleListMyModels)
    g.POST("", handleCreateMyModel)
    g.PUT("/:id", handleUpdateMyModel)
    g.DELETE("/:id", handleDeleteMyModel)
}

func handleListMyModels(c *gin.Context) {
    list, err := service.GetService().ListMyModels()
    if err != nil {
        c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
        return
    }
    c.JSON(http.StatusOK, resp.Success(list))
}

func handleCreateMyModel(c *gin.Context) {
    var m models.MyModel
    if err := c.ShouldBindJSON(&m); err != nil {
        c.JSON(http.StatusBadRequest, resp.Fail(400, err.Error()))
        return
    }
    if err := service.GetService().CreateMyModel(&m); err != nil {
        c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
        return
    }
    c.JSON(http.StatusOK, resp.Success(m))
}

func handleUpdateMyModel(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, resp.Fail(400, "invalid id"))
        return
    }
    var m models.MyModel
    if err := c.ShouldBindJSON(&m); err != nil {
        c.JSON(http.StatusBadRequest, resp.Fail(400, err.Error()))
        return
    }
    m.ID = uint(id)
    if err := service.GetService().UpdateMyModel(&m); err != nil {
        c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
        return
    }
    c.JSON(http.StatusOK, resp.Success(m))
}

func handleDeleteMyModel(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, resp.Fail(400, "invalid id"))
        return
    }
    if err := service.GetService().DeleteMyModel(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
        return
    }
    c.JSON(http.StatusOK, resp.Success(nil))
}
```

## Step 3 — Register in `api/v1/router.go`

```go
func Router(r *gin.RouterGroup) {
    registerSource(r)
    registerView(r)
    registerPromSource(r)
    registerMyModel(r) // add here
}
```

## Response helpers

```go
resp.Success(data)       // {"code":0,"msg":"success","data":...}
resp.Fail(code, msg)     // {"code":N,"msg":"..."}
```

## Common patterns

### Query param filtering
```go
name := c.Query("name") // optional filter
```

### Nested resource (e.g. /parents/:id/children)
```go
g.GET("/:id/children", handleListChildren)

func handleListChildren(c *gin.Context) {
    parentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
    // ...
}
```

### Action endpoint (non-CRUD)
```go
g.POST("/:id/enable", handleEnableMyModel)
```

## Verify

```bash
go build ./...
```
