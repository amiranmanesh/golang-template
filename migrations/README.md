# Database Migrations

This directory contains database migration files for PostgreSQL.

## Structure

```
migrations/postgres/
├── 000001_create_users_table.up.sql    # Migration UP
├── 000001_create_users_table.down.sql  # Migration DOWN
└── ...
```

## Naming Convention

Migration files follow the pattern:
```
{version}_{description}.{direction}.sql
```

- **version**: Sequential number (e.g., 000001, 000002)
- **description**: Brief description in snake_case (e.g., create_users_table)
- **direction**: Either `up` or `down`

## Usage

### Apply all pending migrations
```bash
./bin/template migrate up
```

### Apply limited migrations
```bash
./bin/template migrate up --limit 1
```

### Rollback migrations
```bash
./bin/template migrate down --step 1
```

### Migrate to specific version
```bash
./bin/template migrate to --version 3
```

### Check migration status
```bash
./bin/template migrate status
```

### Force version (use with caution!)
```bash
./bin/template migrate force --version 5
```

## Configuration

Migrations use the database configuration from `config/config.yaml`:

```yaml
database:
  write_postgres:
    host: "localhost"
    port: 5432
    user: "postgres"
    password: "postgres"
    name: "template_db"
    ssl_mode: "disable"
```

## Creating New Migrations

1. Create a new UP migration file:
   ```bash
   touch migrations/postgres/000002_add_users_email_verified.up.sql
   ```

2. Create corresponding DOWN migration file:
   ```bash
   touch migrations/postgres/000002_add_users_email_verified.down.sql
   ```

3. Write your SQL:
   
   **000002_add_users_email_verified.up.sql**:
   ```sql
   ALTER TABLE users ADD COLUMN email_verified BOOLEAN DEFAULT FALSE;
   ```
   
   **000002_add_users_email_verified.down.sql**:
   ```sql
   ALTER TABLE users DROP COLUMN email_verified;
   ```

## Best Practices

1. **Always create both UP and DOWN migrations**
2. **Test migrations in development first**
3. **Use transactions when possible**
4. **Keep migrations small and focused**
5. **Never edit already-applied migrations**
6. **Backup database before running migrations in production**

## Embedded Migrations

To use embedded migrations (compiled into binary):

```bash
./bin/template migrate up --embed
```

This requires the `//go:embed` directive in `cmd/migrate.go`.

## Troubleshooting

### Dirty database state

If a migration fails halfway through, the database might be in a "dirty" state:

```bash
# Check status
./bin/template migrate status

# Force to a known good version
./bin/template migrate force --version 1
```

### Connection issues

Verify your database configuration and ensure PostgreSQL is running:

```bash
psql -h localhost -U postgres -d template_db
```
