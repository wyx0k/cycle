---
name: cycle-new-model
description: Add a new gorm model to the cycle project. Use when the user wants to add a new database model/table. Creates the model file, repo file, and registers it in migrate().
---

# Add a new gorm model to cycle

Follow this checklist exactly. Never deviate from the conventions below.

## Conventions

- Table name prefix: `t_` (implement `TableName() string`)
- Always include `ID uint` as primary key and `LastUpdate time.Time`
- All AutoMigrate calls go in `models/db.go` `migrate()` — never elsewhere
- One model per file, one repo per file

## Custom gorm types (use when appropriate)

Defined in `models/types.go`:

- `StringArr` — `[]string` stored as JSON text
  ```go
  Tags StringArr `gorm:"not null;default:'[]';type:text"`
  ```
- `Selector` — `[][]string` stored as JSON text, defaults to `[["*"]]`
  ```go
  Selector Selector `gorm:"not null;default:'[[\"*\"]]';type:text"`
  ```

## Step 1 — Create `models/<name>.go`

```go
package models

import "time"

type MyModel struct {
    ID         uint      `gorm:"primaryKey;autoIncrement"`
    Name       string    `gorm:"uniqueIndex;not null"`
    // ... fields ...
    Enabled    bool      `gorm:"not null;default:true"`
    LastUpdate time.Time `gorm:"not null"`
}

func (MyModel) TableName() string { return "t_mymodel" }
```

## Step 2 — Create `models/<name>_repo.go`

```go
package models

import "time"

func ListMyModels() ([]MyModel, error) {
    var rows []MyModel
    return rows, DB().Find(&rows).Error
}

func GetMyModel(id uint) (*MyModel, error) {
    var row MyModel
    return &row, DB().First(&row, id).Error
}

func CreateMyModel(m *MyModel) error {
    m.LastUpdate = time.Now()
    return DB().Create(m).Error
}

func UpdateMyModel(m *MyModel) error {
    m.LastUpdate = time.Now()
    return DB().Save(m).Error
}

func DeleteMyModel(id uint) error {
    return DB().Delete(&MyModel{}, id).Error
}
```

If delete needs to cascade, use a transaction:
```go
func DeleteMyModel(id uint) error {
    return DB().Transaction(func(tx *gorm.DB) error {
        if err := tx.Where("my_model_id = ?", id).Delete(&RelatedModel{}).Error; err != nil {
            return err
        }
        return tx.Delete(&MyModel{}, id).Error
    })
}
```

## Step 3 — Register in `models/db.go`

Add to `migrate()`:
```go
func migrate() error {
    return globalDB.AutoMigrate(
        // ... existing models ...
        &MyModel{},
    )
}
```

## Step 4 — Verify

```bash
go build ./...
```
