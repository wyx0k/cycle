package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm/clause"
)

// LoadViewNodes returns all persisted ViewNode rows.
func LoadViewNodes() ([]ViewNode, error) {
	var rows []ViewNode
	return rows, DB().Find(&rows).Error
}

// UpsertViewNode persists or updates a ViewNode by (path, source).
func UpsertViewNode(path, source string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	rec := ViewNode{
		Path:       path,
		Source:     source,
		Data:       raw,
		LastUpdate: time.Now(),
	}
	return DB().Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "path"}, {Name: "source"}},
		DoUpdates: clause.AssignmentColumns([]string{"data", "last_update"}),
	}).Create(&rec).Error
}

// DelViewNode removes the ViewNode matching (path, source).
func DelViewNode(path, source string) error {
	return DB().Where("path = ? AND source = ?", path, source).Delete(&ViewNode{}).Error
}
