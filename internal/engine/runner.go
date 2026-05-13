package engine

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sort"
	"time"
)

type Migration struct {
	Version  uint64
	Name     string
	UpSQL    string
	DownSQL  string
	Checksum string
}

type MigrationRecord struct {
	Version   uint64
	Name      string
	AppliedAt time.Time
	Checksum  string
	DownSQL   string
}

type Adapter interface {
	InitMigrationsTable(ctx context.Context) error
	GetAppliedMigrations(ctx context.Context) ([]MigrationRecord, error)
	ApplyMigration(ctx context.Context, m Migration) error
	RollbackMigration(ctx context.Context, m MigrationRecord) error
}

type Loader interface {
	LoadMigrations() ([]Migration, error)
}

type Migrator struct {
	adapter Adapter
	loader  Loader
}

func NewMigrator(adapter Adapter, loader Loader) *Migrator {
	return &Migrator{adapter: adapter, loader: loader}
}

func checksum(sql string) string {
	h := sha256.Sum256([]byte(sql))
	return fmt.Sprintf("%x", h)
}

func (m *Migrator) Init(ctx context.Context) error {
	return m.adapter.InitMigrationsTable(ctx)
}

func (m *Migrator) Up(ctx context.Context) error {
	if err := m.adapter.InitMigrationsTable(ctx); err != nil {
		return fmt.Errorf("init: %w", err)
	}

	all, err := m.loader.LoadMigrations()
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Version < all[j].Version })

	applied, err := m.adapter.GetAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("get applied: %w", err)
	}

	appliedMap := make(map[uint64]bool)
	for _, r := range applied {
		appliedMap[r.Version] = true
	}

	for _, mig := range all {
		if appliedMap[mig.Version] {
			continue
		}
		mig.Checksum = checksum(mig.UpSQL)
		if err := m.adapter.ApplyMigration(ctx, mig); err != nil {
			return fmt.Errorf("apply %d: %w", mig.Version, err)
		}
		fmt.Printf("✓ Applied migration %d: %s\n", mig.Version, mig.Name)
	}
	return nil
}

func (m *Migrator) Down(ctx context.Context, n int) error {
	applied, err := m.adapter.GetAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("get applied: %w", err)
	}

	for i := 0; i < n && i < len(applied); i++ {
		rec := applied[i]
		if err := m.adapter.RollbackMigration(ctx, rec); err != nil {
			return fmt.Errorf("rollback %d: %w", rec.Version, err)
		}
		fmt.Printf("✓ Rolled back migration %d: %s\n", rec.Version, rec.Name)
	}
	return nil
}

func (m *Migrator) Status(ctx context.Context) error {
	all, err := m.loader.LoadMigrations()
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Version < all[j].Version })

	applied, err := m.adapter.GetAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("get applied: %w", err)
	}
	appliedMap := make(map[uint64]bool)
	for _, r := range applied {
		appliedMap[r.Version] = true
	}

	fmt.Printf("%-10s %-40s %s\n", "Version", "Name", "Status")
	for _, m := range all {
		status := "✗"
		if appliedMap[m.Version] {
			status = "✓"
		}
		fmt.Printf("%-10d %-40s %s\n", m.Version, m.Name, status)
	}
	return nil
}

func (m *Migrator) Redo(ctx context.Context) error {
	applied, err := m.adapter.GetAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("get applied: %w", err)
	}
	if len(applied) == 0 {
		fmt.Println("No migrations to redo")
		return nil
	}
	last := applied[0]
	if err := m.adapter.RollbackMigration(ctx, last); err != nil {
		return fmt.Errorf("rollback: %w", err)
	}
	// Re-apply
	all, err := m.loader.LoadMigrations()
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	for _, mig := range all {
		if mig.Version == last.Version {
			mig.Checksum = checksum(mig.UpSQL)
			if err := m.adapter.ApplyMigration(ctx, mig); err != nil {
				return fmt.Errorf("re-apply %d: %w", mig.Version, err)
			}
			fmt.Printf("✓ Redone migration %d: %s\n", mig.Version, mig.Name)
			break
		}
	}
	return nil
}