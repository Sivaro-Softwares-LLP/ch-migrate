# ch-migrate

A ClickHouse schema migration tool written in Go.

## Why ClickHouse Needs Its Own Migration Tool

ClickHouse is an analytical database with fundamental differences from transactional databases like PostgreSQL:

- **DDL is not transactional** — `ALTER TABLE` operations are atomic but not rollback-able like Postgres
- **Table engines matter** — MergeTree, ReplicatedMergeTree, MaterializedView, etc. have different migration requirements
- **No transaction rollback for DDL** — You cannot wrap schema changes in a transaction and roll back on failure
- **Distributed table state** — ReplicatedMergeTree tables need coordinated schema changes across replicas

`ch-migrate` provides idempotent up/down migrations with proper state tracking in `system.migrations`.

## Quick Start

```bash
# Install
go install github.com/Sivaro-Softwares-LLP/ch-migrate/cmd/ch-migrate@latest

# Or build from source
make build

# Initialize migrations table
ch-migrate --dsn="clickhouse://user:pass@localhost:9000" init

# Run pending migrations
ch-migrate --dsn="clickhouse://user:pass@localhost:9000" up

# Check status
ch-migrate --dsn="clickhouse://user:pass@localhost:9000" status
```

## Commands

| Command | Description |
|---------|-------------|
| `init` | Create the `system.migrations` table |
| `create <name>` | Create a new migration scaffold |
| `up` | Apply all pending migrations |
| `down [n]` | Roll back `n` migrations (default: 1) |
| `status` | Show migration status |
| `redo` | Roll back and re-apply the last migration |

## Migration File Format

Migrations are stored as directories under `./migrations`:

```
migrations/
├── 001_create_users/
│   ├── up.sql
│   └── down.sql
├── 002_add_events_table/
│   ├── up.sql
│   └── down.sql
└── 003_create_aggregations/
    ├── up.sql
    └── down.sql
```

Directory naming: `<version>_<name>` (e.g., `001_create_users`)

### Example Migration

**migrations/001_create_users/up.sql:**
```sql
CREATE TABLE users (
    user_id UInt64,
    username String,
    created_at DateTime DEFAULT now()
) ENGINE = MergeTree()
ORDER BY user_id;
```

**migrations/001_create_users/down.sql:**
```sql
DROP TABLE IF EXISTS users;
```

## Supported ClickHouse Engines

- MergeTree family (MergeTree, ReplacingMergeTree, SummingMergeTree, etc.)
- ReplicatedMergeTree (shared state across replicas handled via idempotent DDL)
- MaterializedView
- Distributed

## Building from Source

```bash
# Clone and build
git clone https://github.com/Sivaro-Softwares-LLP/ch-migrate.git
cd ch-migrate
make build

# Run tests
make test

# Lint
make lint
```

## Environment Variables

- `CH_DSN` — ClickHouse connection string (alternative to `--dsn` flag)

## License

MIT License — see [LICENSE](LICENSE) file.

## Built by Sivaro Labs

Maintained by [Sivaro Labs](https://sivarolabs.com/data/clickhouse/) — diagnostics-first ClickHouse, Kubernetes, and cloud infrastructure engineering.
