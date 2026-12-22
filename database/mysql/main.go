package main

import (
	"database/sql"
	"log/slog"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// slog configuration
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{})
	slog.SetDefault(slog.New(handler))

	dsn := "root:root@/app?parseTime=true"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}

	// Set connection pool settings
	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	defer db.Close()

	if err := db.Ping(); err != nil {
		panic(err)
	}

	slog.Info("Connected to MySQL database successfully")

	// CREATE A TABLE
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(150) NOT NULL UNIQUE,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)
	`

	_, err = db.Exec(query)
	if err != nil {
		panic(err)
	}

	// INSERT DATA
	// query = `INSERT INTO users (name, email) VALUES (?, ?)`

	// result, err := db.Exec(query, "John Doe", "johndoe@email.com")
	// if err != nil {
	// 	panic(err)
	// }

	// id, err := result.LastInsertId()
	// if err != nil {
	// 	panic(err)
	// }

	// slog.Info("Inserted user with ID", "id", id)

	// QUERY DATA
	rows, err := db.Query("SELECT id, name, email, created_at, updated_at FROM users")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	type User struct {
		ID        int64
		Name      string
		Email     string
		CreatedAt time.Time
		UpdatedAt time.Time
	}

	for rows.Next() {
		var user User

		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			panic(err)
		}

		slog.Info("user",
			slog.Int64("id", user.ID),
			slog.String("name", user.Name),
			slog.String("email", user.Email),
			slog.Time("created_at", user.CreatedAt),
			slog.Time("updated_at", user.UpdatedAt),
		)
	}

	if err := rows.Err(); err != nil {
		panic(err)
	}
}
