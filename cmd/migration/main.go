package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

const (
	migrationsPath = "file://migrations"
)

func main() {
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	dbHost := os.Getenv("DATABASE_HOST")
	if dbHost == "" {
		log.Fatal("DATABASE_HOST environment variable not set")
	}

	dbPort := os.Getenv("DATABASE_PORT")
	if dbPort == "" {
		log.Fatal("DATABASE_PORT environment variable not set")
	}

	dbUser := os.Getenv("DATABASE_USERNAME")
	if dbUser == "" {
		dbUser = "root" // default to root if not set
	}

	dbPassword := os.Getenv("DATABASE_PASSWORD")
	if dbPassword == "" {
		dbPassword = "" // default to empty if not set
	}

	dbName := os.Getenv("DATABASE_NAME")
	if dbName == "" {
		log.Fatal("DATABASE_NAME environment variable not set")
	}

	dbURL := fmt.Sprintf("mysql://%s:%s@tcp(%s:%s)/%s?parseTime=true", dbUser, dbPassword, dbHost, dbPort, dbName)

	migration, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		log.Fatalf("Failed to initialize migration: %v", err)
	}
	defer migration.Close()

	switch command {
	case "up":
		if err := runUp(migration); err != nil {
			log.Fatalf("Migration up failed: %v", err)
		}
		fmt.Println("✓ All migrations applied successfully")

	case "down":
		if err := runDown(migration); err != nil {
			log.Fatalf("Migration down failed: %v", err)
		}
		fmt.Println("✓ Last migration rolled back successfully")

	case "down-all":
		if err := runDownAll(migration); err != nil {
			log.Fatalf("Migration down-all failed: %v", err)
		}
		fmt.Println("✓ All migrations rolled back successfully")

	case "status":
		if err := statusMigration(migration); err != nil {
			log.Fatalf("Failed to get migration status: %v", err)
		}

	case "force":
		if len(os.Args) < 3 {
			log.Fatal("force command requires a version number as argument")
		}
		version := os.Args[2]
		if err := forceMigration(migration, version); err != nil {
			log.Fatalf("Force migration failed: %v", err)
		}
		fmt.Printf("✓ Migration version forced to %s\n", version)

	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func runUp(m *migrate.Migrate) error {
	return m.Up()
}

func runDown(m *migrate.Migrate) error {
	return m.Steps(-1)
}

func runDownAll(m *migrate.Migrate) error {
	return m.Down()
}

func statusMigration(m *migrate.Migrate) error {
	version, dirty, err := m.Version()
	if err != nil {
		if err == migrate.ErrNilVersion {
			fmt.Println("Migration status: No migrations applied yet")
			return nil
		}
		return err
	}

	status := "✓ Clean"
	if dirty {
		status = "✗ Dirty (migration interrupted)"
	}

	fmt.Printf("Current migration version: %d\n", version)
	fmt.Printf("Status: %s\n", status)
	return nil
}

func forceMigration(m *migrate.Migrate, version string) error {
	flag.Parse()
	var v int
	_, err := fmt.Sscanf(version, "%d", &v)
	if err != nil {
		return fmt.Errorf("invalid version format: %s", version)
	}
	return m.Force(v)
}

func printUsage() {
	fmt.Println(`
Migration commands:
  go run cmd/migration/main.go up       - Apply all pending migrations
  go run cmd/migration/main.go down     - Rollback the last migration
  go run cmd/migration/main.go down-all - Rollback all migrations
  go run cmd/migration/main.go status   - Show current migration status
  go run cmd/migration/main.go force <version> - Force migration to specific version

Environment variable required:
  DATABASE_URL - MySQL connection string (e.g., mysql://user:pass@localhost:3306/dbname?parseTime=true)
	`)
}
