package chadapter

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Sivaro-Softwares-LLP/ch-migrate/internal/engine"
)

type Adapter struct {
	db *sql.DB
}

func New(db *sql.DB) *Adapter {
	return &Adapter{db: db}
}

func (a *Adapter) InitMigrationsTable(ctx context.Context) error {
	_, err := a.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS migrations (
			version     UInt64,
			name        String,
			applied_at  DateTime DEFAULT now(),
			checksum    String,
			down_sql    String
		) ENGINE = MergeTree()
		ORDER BY version
	`)
	return err
}

func (a *Adapter) GetAppliedMigrations(ctx context.Context) ([]engine.MigrationRecord, error) {
	rows, err := a.db.QueryContext(ctx, `
		SELECT version, name, applied_at, checksum, down_sql
		FROM migrations
		ORDER BY version DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []engine.MigrationRecord
	if err := rows.Err(); err != nil {
	    return nil, fmt.Errorf("rows iteration: %w", err)
	}
	for rows.Next() {
		var r engine.MigrationRecord
		var appliedAt time.Time
		if err := rows.Scan(&r.Version, &r.Name, &appliedAt, &r.Checksum, &r.DownSQL); err != nil {
			return nil, err
		}
		r.AppliedAt = appliedAt
		records = append(records, r)
	}
	return records, nil
}

func (a *Adapter) ApplyMigration(ctx context.Context, m engine.Migration) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, m.UpSQL); err != nil {
		return fmt.Errorf("apply migration %d: %w", m.Version, err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO migrations (version, name, checksum, down_sql)
		VALUES (?, ?, ?, ?)
	`, m.Version, m.Name, m.Checksum, m.DownSQL)
	if err != nil {
		return fmt.Errorf("record migration %d: %w", m.Version, err)
	}

	return tx.Commit()
}

func (a *Adapter) RollbackMigration(ctx context.Context, m engine.MigrationRecord) error {
	if m.DownSQL == "" {
		return fmt.Errorf("migration %d has no down SQL", m.Version)
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, m.DownSQL); err != nil {
		return fmt.Errorf("rollback migration %d: %w", m.Version, err)
	}

	_, err = tx.ExecContext(ctx, `ALTER TABLE migrations DELETE WHERE version = ?`, m.Version)
	if err != nil {
		return fmt.Errorf("remove migration record %d: %w", m.Version, err)
	}

	return tx.Commit()
}