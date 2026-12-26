package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type sqlDB = sql.DB

func openSQLite(path string) (*sql.DB, error) {
	return sql.Open("sqlite", path)
}
