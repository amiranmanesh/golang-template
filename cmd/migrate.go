package cmd

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"template/config"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source"
	"github.com/golang-migrate/migrate/v4/source/file"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
	"github.com/spf13/cobra"
)

// embeddedMigrations would require migrations to be in cmd/ subdirectory
// For now, use file-based migrations with --dir flag
// To use embedded migrations, move migrations folder under cmd/ or create separate migration package
//
// Example if migrations were in cmd/migrations/:
// //go:embed migrations/*.sql
// var embeddedMigrations embed.FS

var embeddedMigrations embed.FS

var (
	migDir      string
	migUseEmbed bool
	migLimit    int
	migSteps    int
	migVersion  int
	migConfPath string
	migConfDir  = "./config/config.yaml"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run database migrations",
	Long:  `Manage database migrations - apply, rollback, and check migration status.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "Apply all pending migrations (or --limit N)",
	Long:  `Run all pending database migrations up to the latest version.`,
	Example: `  template migrate up
  template migrate up --limit 1
  template migrate up --config ./config/production.yaml`,
	RunE: func(cmd *cobra.Command, args []string) error {
		start := time.Now()
		m, cleanup, err := openMigrator()
		if err != nil {
			return err
		}
		defer cleanup()

		log.Println("📦 Running UP migrations...")

		if migLimit > 0 {
			err = m.Steps(migLimit)
		} else {
			err = m.Up()
		}

		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("✅ No new migrations to apply.")
			return nil
		}
		if err != nil {
			return err
		}

		v, dirty, _ := m.Version()
		log.Printf("✅ Migration UP complete — current version: %d (dirty=%v) [%.2fs]", v, dirty, time.Since(start).Seconds())
		return nil
	},
}

var migrateDownCmd = &cobra.Command{
	Use:   "down",
	Short: "Rollback last N migrations (--step required)",
	Long:  `Rollback the most recent database migration(s).`,
	Example: `  template migrate down --step 1
  template migrate down --step 2`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if migSteps <= 0 {
			return errors.New("--step must be > 0")
		}
		start := time.Now()
		m, cleanup, err := openMigrator()
		if err != nil {
			return err
		}
		defer cleanup()

		log.Printf("🔻 Rolling back %d migration(s)...", migSteps)
		err = m.Steps(-migSteps)
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("✅ No migrations to rollback.")
			return nil
		}
		if err != nil {
			return err
		}

		v, dirty, _ := m.Version()
		log.Printf("✅ Rollback complete — current version: %d (dirty=%v) [%.2fs]", v, dirty, time.Since(start).Seconds())
		return nil
	},
}

var migrateToCmd = &cobra.Command{
	Use:   "to",
	Short: "Migrate to a specific version (--version N)",
	Long:  `Migrate the database to a specific version.`,
	Example: `  template migrate to --version 3
  template migrate to --version 0  # rollback all`,
	RunE: func(cmd *cobra.Command, args []string) error {
		start := time.Now()
		m, cleanup, err := openMigrator()
		if err != nil {
			return err
		}
		defer cleanup()

		log.Printf("📍 Migrating to version %d ...", migVersion)
		if err := m.Migrate(uint(migVersion)); err != nil {
			return err
		}

		v, dirty, _ := m.Version()
		log.Printf("✅ Migrated to version %d (dirty=%v) [%.2fs]", v, dirty, time.Since(start).Seconds())
		return nil
	},
}

var migrateForceCmd = &cobra.Command{
	Use:     "force",
	Short:   "Force set version without executing migrations (--version N)",
	Long:    `Force the migration version to a specific number without running migrations. Use with caution!`,
	Example: `  template migrate force --version 5`,
	RunE: func(cmd *cobra.Command, args []string) error {
		m, cleanup, err := openMigrator()
		if err != nil {
			return err
		}
		defer cleanup()

		log.Printf("⚙️  Forcing version to %d ...", migVersion)
		if err := m.Force(migVersion); err != nil {
			return err
		}
		log.Printf("✅ Version forced to %d", migVersion)
		return nil
	},
}

var migrateStatusCmd = &cobra.Command{
	Use:     "status",
	Short:   "Show current migration version and dirty state",
	Long:    `Display the current migration version and whether the database is in a dirty state.`,
	Example: `  template migrate status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		m, cleanup, err := openMigrator()
		if err != nil {
			return err
		}
		defer cleanup()

		v, dirty, err := m.Version()
		if errors.Is(err, migrate.ErrNilVersion) {
			log.Println("📭 No migration applied yet (empty database).")
			return nil
		}
		if err != nil {
			return err
		}
		log.Printf("📊 Current migration version: %d (dirty=%v)", v, dirty)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)
	migrateCmd.AddCommand(migrateUpCmd, migrateDownCmd, migrateToCmd, migrateForceCmd, migrateStatusCmd)

	migrateCmd.PersistentFlags().StringVar(&migConfPath, "conf", migConfDir, "Path to configuration file")
	migrateCmd.PersistentFlags().StringVar(&migDir, "dir", "./migrations/postgres", "Migrations directory")
	migrateCmd.PersistentFlags().BoolVar(&migUseEmbed, "embed", false, "Use embedded migrations")

	migrateUpCmd.Flags().IntVar(&migLimit, "limit", 0, "Apply only N up migrations")
	migrateDownCmd.Flags().IntVar(&migSteps, "step", 0, "Rollback N steps")
	migrateToCmd.Flags().IntVar(&migVersion, "version", 0, "Target version for migrate-to")
	migrateForceCmd.Flags().IntVar(&migVersion, "version", 0, "Target version for force")
}

// ---------------- Helpers ----------------

func openMigrator() (*migrate.Migrate, func(), error) {
	// Use migConfPath if set, otherwise fall back to cfgFile from root
	configPath := migConfPath
	if configPath == "" && cfgFile != "" {
		configPath = cfgFile
	}
	if configPath == "" {
		configPath = migConfDir
	}

	if err := config.ParseConfig(configPath, &config.Cfg); err != nil {
		return nil, func() {}, fmt.Errorf("failed to parse config: %w", err)
	}

	cleanup := func() {}

	dsn := mustPostgresDatabaseURL()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, cleanup, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, cleanup, err
	}

	pgConf := &postgres.Config{
		MigrationsTable: "schema_migrations",
	}
	driver, err := postgres.WithInstance(db, pgConf)
	if err != nil {
		_ = db.Close()
		return nil, cleanup, err
	}

	var src source.Driver
	if migUseEmbed {
		src, err = iofs.New(embeddedMigrations, "migrations/postgres")
	} else {
		absDir, _ := filepath.Abs(migDir)
		src, err = (&file.File{}).Open("file://" + absDir)
	}
	if err != nil {
		_ = db.Close()
		return nil, cleanup, err
	}

	srcType := "iofs"
	if !migUseEmbed {
		srcType = "file"
	}

	log.Printf("🔗 Using source: %s | dir=%s", srcType, migDir)
	log.Printf("🗄️  Connecting to DB: %s", config.Cfg.Database.WPostgres.Host)

	m, err := migrate.NewWithInstance(srcType, src, "postgres", driver)
	if err != nil {
		_ = db.Close()
		return nil, cleanup, err
	}

	cleanup = func() {
		_, _ = m.Close()
	}

	return m, cleanup, nil
}

func mustPostgresDatabaseURL() string {
	db := config.Cfg.Database.WPostgres
	if db.Host == "" || db.User == "" || db.Password == "" || db.Name == "" {
		panic("incomplete database config: missing host/user/password/name")
	}

	port := fmt.Sprintf("%d", db.Port)
	if port == "0" {
		port = "5432"
	}

	ssl := db.SSLMode
	if strings.TrimSpace(ssl) == "" {
		ssl = "disable"
	}

	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		urlEscape(db.User),
		urlEscape(db.Password),
		db.Host,
		port,
		db.Name,
		ssl,
	)
}

func urlEscape(s string) string {
	r := strings.NewReplacer("@", "%40", ":", "%3A", "/", "%2F")
	return r.Replace(s)
}
