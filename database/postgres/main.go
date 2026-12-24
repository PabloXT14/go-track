package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dsn := "postgres://pg:password123@localhost:5432/app"

	ctx := context.Background()

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Set connection pool settings
	db.Config().MaxConnLifetime = time.Minute * 3
	db.Config().MaxConns = 10
	db.Config().MinConns = 10

	if err := db.Ping(ctx); err != nil {
		panic(err)
	}

	slog.Info("Connected to PostgreSQL database successfully")

	// CREATE A TABLE
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(150) NOT NULL UNIQUE,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`

	_, err = db.Exec(ctx, query)
	if err != nil {
		panic(err)
	}

	// INSERT DATA
	// query = `INSERT INTO users (name, email) VALUES ($1, $2)`

	// _, err = db.Exec(ctx, query, "John Doe", "john.doe@example.com")
	// if err != nil {
	// 	panic(err)
	// }

	// slog.Info("Data inserted into PostgreSQL database successfully")

	// QUERY DATA
	rows, err := db.Query(ctx, "SELECT id, name, email, created_at, updated_at FROM users")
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

		slog.Info("User:", "id", user.ID, "name", user.Name, "email", user.Email, "created_at", user.CreatedAt, "updated_at", user.UpdatedAt)
	}

	slog.Info("Data queried from PostgreSQL database successfully")

	if err := rows.Err(); err != nil {
		panic(err)
	}
}
