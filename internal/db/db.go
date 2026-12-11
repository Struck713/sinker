package db

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"

	_ "github.com/glebarez/go-sqlite"
)

//go:embed migrations/*
var migrations embed.FS

type Db struct {
	Connection *sql.DB
}

func New() *Db {
	return &Db{}
}

func (db *Db) Connect(ctx context.Context) error {
	conn, err := sql.Open("sqlite", "./notifications.db")
	if err != nil {
		return err
	}

	if err := conn.PingContext(ctx); err != nil {
		return err
	}

	db.Connection = conn
	return nil
}

func (db *Db) Migrate(ctx context.Context) error {
	if db.Connection == nil {
		return errors.New("no db to migrate")
	}

	migrationFiles, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}

	latest := len(migrationFiles)
	var version int
	if err := db.Connection.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}

	if latest > version {
		tx, err := db.Connection.BeginTx(ctx, nil)
		defer tx.Rollback()

		if err != nil {
			return err
		}

		for _, migration := range migrationFiles {
			migrationFile, err := migrations.ReadFile("migrations/" + migration.Name())
			if err != nil {
				return err
			}

			if _, err := tx.ExecContext(ctx, string(migrationFile)); err != nil {
				return err
			}

		}

		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", len(migrationFiles))); err != nil {
			return err
		}

		return tx.Commit()
	}

	return nil
}
