package main

import (
	"database/sql"
	"fmt"
	"log/slog"

	_ "modernc.org/sqlite"

	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func main() {
	// sqliteWithDefaultInterfaceFromGo()
	sqliteWithZombiezenInterface()
}

func sqliteWithDefaultInterfaceFromGo() {
	db, err := sql.Open("sqlite", "./app.db")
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

func sqliteWithZombiezenInterface() {
	// :memory: creates a temporary database in RAM that is discarded when the connection is closed.
	conn, err := sqlite.OpenConn(":memory:", sqlite.OpenReadWrite|sqlite.OpenCreate)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	// Execute a simple SQL statement and print the result.
	err = sqlitex.ExecuteTransient(
		conn,
		"SELECT 'Hello, World!'",
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				fmt.Println(stmt.ColumnText(0))
				return nil
			},
		})

	if err != nil {
		panic(err)
	}
}
