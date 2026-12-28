package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/Sivaro-Softwares-LLP/ch-migrate/internal/clickhouse"
	"github.com/Sivaro-Softwares-LLP/ch-migrate/internal/engine"
	"github.com/Sivaro-Softwares-LLP/ch-migrate/internal/parser"
)

func main() {
	host := flag.String("host", getEnv("CH_HOST", "localhost"), "ClickHouse host")
	port := flag.String("port", getEnv("CH_PORT", "9000"), "ClickHouse native port")
	dbName := flag.String("db", getEnv("CH_DB", "default"), "Database name")
	user := flag.String("user", getEnv("CH_USER", "default"), "Username")
	pass := flag.String("password", getEnv("CH_PASSWORD", ""), "Password")
	dir := flag.String("dir", "./migrations", "migrations directory")
	flag.Parse()

	conn := clickhouse.OpenDB(&clickhouse.Options{
		Addr: []string{*host + ":" + *port},
		Auth: clickhouse.Auth{
			Database: *dbName,
			Username: *user,
			Password: *pass,
		},
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		DialTimeout: 10 * time.Second,
		Compression: &clickhouse.Compression{
			Method: clickhouse.CompressionLZ4,
		},
	})
	if conn == nil {
		fmt.Fprintln(os.Stderr, "ERROR: failed to create ClickHouse connection")
		os.Exit(1)
	}
	defer conn.Close()

	adapter := chadapter.New(conn)
	migrator := engine.NewMigrator(adapter, parser.NewFSLoader(*dir))

	ctx, cancel := context.WithTimeout(context.Background(), getTimeout())
	defer cancel()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("Commands: init, create <name>, up, down, status, redo")
		os.Exit(0)
	}

	var err error
	switch args[0] {
	case "init":
		err = migrator.Init(ctx)
	case "up":
		err = migrator.Up(ctx)
	case "down":
		n := 1
		if len(args) > 1 {
			fmt.Sscanf(args[1], "%d", &n)
		}
		err = migrator.Down(ctx, n)
	case "status":
		err = migrator.Status(ctx)
	case "redo":
		err = migrator.Redo(ctx)
	case "create":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: ch-migrate create <name>")
			os.Exit(1)
		}
		err = parser.CreateMigration(*dir, args[1])
	default:
		fmt.Printf("Unknown command: %s\n", args[0])
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}

func getTimeout() time.Duration {
	d := 30 * time.Second
	if v := os.Getenv("CH_MIGRATE_TIMEOUT"); v != "" {
		if p, err := time.ParseDuration(v); err == nil {
			d = p
		}
	}
	return d
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}