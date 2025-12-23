package db

import (
	"database/sql"
	"embed"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
)

// This is just an example implementation. Real implementation should use connection pools.

//go:embed migrations/*.sql
var fs embed.FS

func Connect() (*sql.DB, error) {
	sourceDriver, err := iofs.New(fs, "migrations")
	if err != nil {
		return nil, fmt.Errorf("error setting up migrations source driver: %w", err)
	}

	db, err := sql.Open("postgres", "postgres://postgres:12345678@localhost:5432/postgres?sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf("error opening database connection: %w", err)
	}

	dbDriver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return nil, fmt.Errorf("error setting up migrations db driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", sourceDriver, "postgres", dbDriver)
	if err != nil {
		return nil, fmt.Errorf("error setting up migrations: %w", err)
	}

	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		return nil, fmt.Errorf("error migrating database: %w", err)
	}

	return db, nil
}
