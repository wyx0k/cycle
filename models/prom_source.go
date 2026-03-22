package models

import "time"

// PromSource represents a Prometheus/VictoriaMetrics endpoint configuration.
type PromSource struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"uniqueIndex;not null" json:"name"`
	URL         string    `gorm:"not null" json:"url"`
	Interval    string    `gorm:"not null;default:'30s'" json:"interval"`
	LabelAsPath string    `gorm:"not null" json:"label_as_path"` // prom label name mapped to view path, e.g. "ip"
	ViewPrefix  string    `gorm:"not null" json:"view_prefix"`   // view path prefix, e.g. "assets"
	// Selector: OR of AND-groups of label terms. "*" = all, "foo" = exact, "foo*" = prefix.
	// e.g. [["linux","cpu"],["windows"]] means (linux AND cpu) OR windows
	Selector   Selector  `gorm:"not null;default:'[[\"*\"]]';type:text" json:"selector"`
	Enabled    bool      `gorm:"not null;default:true" json:"enabled"`
	LastUpdate time.Time `gorm:"not null" json:"last_update"`
}

func (PromSource) TableName() string { return "t_prom_source" }

// PromRule is a reusable promql query rule tagged with labels for selector matching.
type PromRule struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name       string    `gorm:"uniqueIndex;not null" json:"name"`
	Expr       string    `gorm:"not null" json:"expr"`
	Labels     StringArr `gorm:"not null;default:'[]';type:text" json:"labels"`
	Enabled    bool      `gorm:"not null;default:true" json:"enabled"`
	LastUpdate time.Time `gorm:"not null" json:"last_update"`
}

func (PromRule) TableName() string { return "t_prom_rule" }
