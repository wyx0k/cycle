package models

import "time"

// ViewNode persists a single source entry in the view tree.
type ViewNode struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Path       string    `gorm:"not null;index:idx_path_source,unique" json:"path"`
	Source     string    `gorm:"not null;index:idx_path_source,unique" json:"source"`
	Data       []byte    `gorm:"type:blob" json:"data"`
	LastUpdate time.Time `gorm:"not null" json:"last_update"`
}

func (ViewNode) TableName() string { return "t_viewnode" }
