package models

import (
	"fmt"

	"cycle/config"

	"github.com/wyx0k/fkit"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var globalDB *gorm.DB

// DB returns the initialised *gorm.DB. Panics if Init has not been called.
func DB() *gorm.DB {
	if globalDB == nil {
		panic("models: DB not initialised, call models.Init first")
	}
	return globalDB
}

// Init is the fkit InitHook that opens the database connection.
func Init(ctx *fkit.FkitContext[config.Config]) (fkit.CloseHook[config.Config], error) {
	cfg := ctx.Conf().DB
	db, err := open(cfg)
	if err != nil {
		return nil, fmt.Errorf("models: open db: %w", err)
	}
	globalDB = db
	if err := migrate(); err != nil {
		return nil, fmt.Errorf("models: migrate: %w", err)
	}
	ctx.Logger().Infof("[models] connected to %s", cfg.Driver)
	return func(_ *fkit.FkitContext[config.Config], _ int) error {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}, nil
}

func migrate() error {
	return globalDB.AutoMigrate(
		&ViewNode{},
		&PromSource{},
		&PromRule{},
	)
}

func open(cfg config.DBConf) (*gorm.DB, error) {
	switch cfg.Driver {
	case "postgres":
		return gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{})
	case "sqlite", "":
		dsn := cfg.DSN
		if dsn == "" {
			dsn = "cycle.db"
		}
		return gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	default:
		return nil, fmt.Errorf("unsupported driver %q (add the import and case)", cfg.Driver)
	}
}
