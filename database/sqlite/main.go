package main

import (
	"database/sql"
	"log/slog"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./app.db")
	if err != nil {
		panic(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		panic(err)
	}

	slog.Info("Connected to SQLite database successfully")

	// CREATE TABLE

	createTableSQL := `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE
	);`

	result, err := db.Exec(createTableSQL)
	if err != nil {
		panic(err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		panic(err)
	}

	slog.Info("Rows affected", slog.Int64("count", rowsAffected))

	// INSERT DATA

	insertUserSQL := `INSERT INTO users (name, email) VALUES (?, ?)`
	result, err = db.Exec(insertUserSQL, "John Doe", "johndoe@email.com")
	if err != nil {
		panic(err)
	}

	rowsAffected, err = result.RowsAffected()
	if err != nil {
		panic(err)
	}
	slog.Info("Inserted user successfully")
	slog.Info("Rows affected", slog.Int64("count", rowsAffected))

	// QUERY DATA

	type User struct {
		ID    int64
		Name  string
		Email string
	}

	var user User

	queryUserSQL := `SELECT id, name, email FROM users WHERE email = ?`
	err = db.QueryRow(queryUserSQL, "johndoe@email.com").Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		panic(err)
	}

	slog.Info("Queried user successfully", slog.Any("user", user))
}
