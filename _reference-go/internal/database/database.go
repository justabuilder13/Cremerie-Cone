package database

import (
	"database/sql"
	"embed"
	"fmt"

	_ "modernc.org/sqlite"
)

//go:embed cities.sql schema.sql
var initializationFiles embed.FS

func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	if err := initialize(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func initialize(db *sql.DB) error {
	for _, name := range []string{"cities.sql", "schema.sql"} {
		statements, err := initializationFiles.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read embedded database initialization file %s: %w", name, err)
		}

		if _, err := db.Exec(string(statements)); err != nil {
			return fmt.Errorf("execute database initialization file %s: %w", name, err)
		}
	}

	return nil
}
