package dbx

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Options struct {
	Driver string
	DSN    string
}

func Open(opts Options) (*gorm.DB, error) {
	switch opts.Driver {
	case "mysql":
		return gorm.Open(mysql.Open(opts.DSN), &gorm.Config{})
	case "postgres":
		return gorm.Open(postgres.Open(opts.DSN), &gorm.Config{})
	case "sqlite":
		return gorm.Open(sqlite.Open(opts.DSN), &gorm.Config{})
	case "":
		return nil, nil
	default:
		return nil, fmt.Errorf("unsupported db driver: %s", opts.Driver)
	}
}
