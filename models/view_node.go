package models

import "time"

// ViewNode persists a single source entry in the view tree.
type ViewNode struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"`
	Path        string    `gorm:"not null;index:idx_path_source,unique"`
	Source      string    `gorm:"not null;index:idx_path_source,unique"`
	Data        []byte    `gorm:"type:blob"`
	LastUpdate  time.Time `gorm:"not null"`
}

func (ViewNode) TableName() string { return "t_viewnode" }
