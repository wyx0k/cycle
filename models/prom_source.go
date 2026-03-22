package models

import "time"

// PromSource represents a Prometheus/VictoriaMetrics endpoint configuration.
type PromSource struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"`
	Name        string    `gorm:"uniqueIndex;not null"`
	URL         string    `gorm:"not null"`
	Interval    string    `gorm:"not null;default:'30s'"`
	LabelAsPath string    `gorm:"not null"` // prom label name mapped to view path, e.g. "ip"
	ViewPrefix  string    `gorm:"not null"` // view path prefix, e.g. "assets"
	// Selector: OR of AND-groups of label terms. "*" = all, "foo" = exact, "foo*" = prefix.
	// e.g. [["linux","cpu"],["windows"]] means (linux AND cpu) OR windows
	Selector    Selector     `gorm:"not null;default:'[[\"*\"]]';type:text"`
	Enabled    bool      `gorm:"not null;default:true"`
	LastUpdate time.Time `gorm:"not null"`
}

func (PromSource) TableName() string { return "t_prom_source" }

// PromRule is a reusable promql query rule tagged with labels for selector matching.
type PromRule struct {
	ID         uint      `gorm:"primaryKey;autoIncrement"`
	Name       string    `gorm:"uniqueIndex;not null"`
	Expr       string    `gorm:"not null"`
	Labels     StringArr `gorm:"not null;default:'[]';type:text"`
	Enabled    bool      `gorm:"not null;default:true"`
	LastUpdate time.Time `gorm:"not null"`
}

func (PromRule) TableName() string { return "t_prom_rule" }
