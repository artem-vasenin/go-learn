package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func openDatabase() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "todo.db")
	if err != nil {
		return nil, err
	}

	if err := initDatabase(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func initDatabase(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			completed BOOLEAN NOT NULL DEFAULT 0
		)
	`

	_, err := db.Exec(query)

	return err
}
