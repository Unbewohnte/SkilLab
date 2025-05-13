package migrator

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

type Migration struct {
	Version   string
	FileName  string
	Direction string // "up" or "down"
}

// Creates migrations table if it doesn't exist
func ensureMigrationsTable(db *sqlx.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP NOT NULL
		)
	`)
	return err
}

// Returns map of applied migrations
func getAppliedMigrations(db *sqlx.DB) (map[string]bool, error) {
	migrations := make(map[string]bool)

	rows, err := db.Query("SELECT version FROM migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		migrations[version] = true
	}
	return migrations, nil
}

// Reads and sorts migration files from directory
func readMigrationFiles(dir string) ([]Migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var migrations []Migration
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		parts := strings.Split(entry.Name(), ".")
		if len(parts) != 3 || parts[2] != "sql" {
			continue // Skip non-migration files
		}

		version := strings.Split(parts[0], "_")[0]
		migrations = append(migrations, Migration{
			Version:   version,
			FileName:  entry.Name(),
			Direction: parts[1],
		})
	}

	// Sort by version then direction (down comes after up)
	sort.Slice(migrations, func(i, j int) bool {
		vi, _ := strconv.Atoi(migrations[i].Version)
		vj, _ := strconv.Atoi(migrations[j].Version)
		if vi == vj {
			return migrations[i].Direction == "up"
		}
		return vi < vj
	})

	return migrations, nil
}

func RollbackMigrations(db *sqlx.DB, migrationsDir string, steps int) error {
	if steps < 1 {
		return fmt.Errorf("steps must be at least 1")
	}

	// Get applied migrations
	applied, err := getAppliedMigrations(db)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	// Read all migration files
	allMigrations, err := readMigrationFiles(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migration files: %w", err)
	}

	// Create version->migration map
	migrationMap := make(map[string]Migration)
	for _, m := range allMigrations {
		migrationMap[m.Version+"_"+m.Direction] = m
	}

	// Get sorted list of applied versions
	var appliedVersions []string
	for v := range applied {
		appliedVersions = append(appliedVersions, v)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(appliedVersions)))

	// Rollback specified number of steps
	rolledBack := 0
	for _, version := range appliedVersions {
		if rolledBack >= steps {
			break
		}

		// Find corresponding down migration
		downKey := version + "_down"
		downMigration, exists := migrationMap[downKey]
		if !exists {
			return fmt.Errorf("no down migration found for version %s", version)
		}

		// Read down migration content
		content, err := os.ReadFile(filepath.Join(migrationsDir, downMigration.FileName))
		if err != nil {
			return fmt.Errorf("failed to read down migration %s: %w", version, err)
		}

		// Execute in transaction
		tx, err := db.Beginx()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		// Execute down migration
		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute down migration %s: %w", version, err)
		}

		// Remove migration record
		if _, err := tx.Exec(
			"DELETE FROM migrations WHERE version = $1",
			version,
		); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to remove migration record %s: %w", version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit transaction for rollback %s: %w", version, err)
		}

		fmt.Printf("Successfully rolled back migration %s\n", version)
		rolledBack++
	}

	return nil
}

// Main function to run migrations
func RunMigrations(db *sqlx.DB, migrationsDir string) error {
	if err := ensureMigrationsTable(db); err != nil {
		return fmt.Errorf("failed to ensure migrations table: %w", err)
	}

	applied, err := getAppliedMigrations(db)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	allMigrations, err := readMigrationFiles(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migration files: %w", err)
	}

	for _, m := range allMigrations {
		if m.Direction != "up" {
			continue
		}

		if applied[m.Version] {
			continue
		}

		content, err := os.ReadFile(filepath.Join(migrationsDir, m.FileName))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", m.FileName, err)
		}

		tx, err := db.Beginx()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute migration %s: %w", m.Version, err)
		}

		if _, err := tx.Exec(
			"INSERT INTO migrations (version, applied_at) VALUES ($1, $2)",
			m.Version,
			time.Now(),
		); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to record migration %s: %w", m.Version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit transaction for migration %s: %w", m.Version, err)
		}

		fmt.Printf("Successfully applied migration %s\n", m.Version)
	}

	return nil
}
