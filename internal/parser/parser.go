package parser

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Sivaro-Softwares-LLP/ch-migrate/internal/engine"
)

type FSLoader struct {
	dir string
}

func NewFSLoader(dir string) *FSLoader {
	return &FSLoader{dir: dir}
}

func (l *FSLoader) LoadMigrations() ([]engine.Migration, error) {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read migrations dir %s: %w", l.dir, err)
	}

	var migrations []engine.Migration
	for _, e := range entries {
		if e.IsDir() {
			m, err := loadMigrationDir(filepath.Join(l.dir, e.Name()))
			if err != nil {
				continue
			}
			migrations = append(migrations, m)
		}
	}

	sort.Slice(migrations, func(i, j int) bool { return migrations[i].Version < migrations[j].Version })
	return migrations, nil
}

func loadMigrationDir(dir string) (engine.Migration, error) {
	name := filepath.Base(dir)

	// Parse version from directory name: 001_create_table or 001
	parts := strings.SplitN(name, "_", 2)
	version, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return engine.Migration{}, fmt.Errorf("invalid migration dir name %q: %w", name, err)
	}

	displayName := name
	if len(parts) > 1 {
		displayName = parts[1]
	}

	upBytes, err := os.ReadFile(filepath.Join(dir, "up.sql"))
	if err != nil {
		return engine.Migration{}, fmt.Errorf("missing up.sql in %s: %w", dir, err)
	}
	downBytes, _ := os.ReadFile(filepath.Join(dir, "down.sql"))

	upSQL := string(upBytes)
	downSQL := string(downBytes)
	h := sha256.Sum256([]byte(upSQL))

	return engine.Migration{
		Version:  version,
		Name:     displayName,
		UpSQL:    upSQL,
		DownSQL:  downSQL,
		Checksum: fmt.Sprintf("%x", h),
	}, nil
}

func CreateMigration(dir, name string) error {
	timestamp := time.Now().UnixMilli()
	migDir := filepath.Join(dir, fmt.Sprintf("%d_%s", timestamp, name))
	if err := os.MkdirAll(migDir, 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	for _, f := range []string{"up.sql", "down.sql"} {
		if err := os.WriteFile(filepath.Join(migDir, f), []byte("-- Migration: "+name+"\n"), 0644); err != nil {
			return fmt.Errorf("write %s: %w", f, err)
		}
	}

	fmt.Printf("Created: %s\n", migDir)
	return nil
}