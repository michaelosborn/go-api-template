package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"go.uber.org/fx"
)

func CreateConnection(lc fx.Lifecycle) *sql.DB {
	db, err := sql.Open("mysql", os.Getenv("DB_DSN"))
	fmt.Println("Connected to mysql", os.Getenv("DB_DSN"))

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			if err != nil {
				return err
			}
			return db.Ping()
		},
		OnStop: func(context.Context) error {
			return db.Close()
		},
	})

	return db
}
