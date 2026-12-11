// Package store opens the SQLite database, migrates it, and reads the catalog.
//
// The driver is modernc.org/sqlite, which is pure Go, so the binary does not
// need CGO or a system libsqlite. That keeps the Docker image and the droplet
// deploy simple.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // registers the "sqlite" database/sql driver
)

//go:embed migrations/*.sql
var migrationFS embed.FS

//go:embed seed.sql
var seedSQL string

// ErrNotFound is returned when a slug or page is not in the database.
var ErrNotFound = errors.New("not found")

// Store is the open database plus the sqlc query set.
type Store struct {
	db *sql.DB
	q  *Queries
}

// Open creates parent directories and opens the database in WAL mode.
//
// Pragmas are part of the DSN so every pooled connection gets them.
// foreign_keys is off by default in SQLite; without it the ON DELETE
// clauses in the schema do nothing.
func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("empty database path")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("database path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	// Build the DSN by hand. url.Values.Encode would turn the pragma
	// parentheses into %28/%29, which this driver does not treat as pragmas.
	dsn := "file:" + filepath.ToSlash(abs) + "?" + strings.Join([]string{
		"_pragma=foreign_keys(1)",
		"_pragma=journal_mode(WAL)",
		"_pragma=busy_timeout(5000)",
		"_pragma=synchronous(NORMAL)",
	}, "&")
	if _, err := url.Parse(dsn); err != nil {
		return nil, fmt.Errorf("database dsn: %w", err)
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// WAL allows concurrent readers. The pool stays small because SQLite
	// still has a single writer; busy_timeout covers the short wait.
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Store{db: db, q: New(db)}, nil
}

// Close releases the database file.
func (s *Store) Close() error {
	return s.db.Close()
}

// Ping reports whether the database answers. /healthz uses it.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// gooseMu serializes goose's process-global dialect and logger settings.
var gooseMu sync.Mutex

type gooseLog struct{}

func (gooseLog) Printf(format string, v ...interface{}) {
	slog.Debug(fmt.Sprintf(format, v...))
}

func (gooseLog) Fatalf(format string, v ...interface{}) {
	slog.Error(fmt.Sprintf(format, v...))
}

// Migrate applies every embedded goose migration that has not run yet.
// Serve calls this on startup so a new droplet does not need a separate step,
// and `site migrate` calls it on its own.
func (s *Store) Migrate(ctx context.Context) error {
	gooseMu.Lock()
	defer gooseMu.Unlock()

	goose.SetBaseFS(migrationFS)
	goose.SetLogger(gooseLog{})
	if err := goose.SetDialect("sqlite3"); err != nil {
		return fmt.Errorf("goose dialect: %w", err)
	}
	if err := goose.UpContext(ctx, s.db, "migrations"); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

// Seed loads the embedded catalog. Inserts use ON CONFLICT DO NOTHING, so
// running it twice does not duplicate rows or overwrite later edits.
func (s *Store) Seed(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, stmt := range splitSQL(seedSQL) {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
	}
	return tx.Commit()
}

// splitSQL breaks a script on semicolons that are not inside a string.
// Book descriptions contain semicolons, so a naive strings.Split would
// cut a statement in half.
func splitSQL(script string) []string {
	var stmts []string
	var b strings.Builder
	inQuote := false
	for i := 0; i < len(script); i++ {
		c := script[i]
		if c == '\'' {
			if inQuote && i+1 < len(script) && script[i+1] == '\'' {
				b.WriteByte('\'')
				b.WriteByte('\'')
				i++
				continue
			}
			inQuote = !inQuote
			b.WriteByte(c)
			continue
		}
		if c == ';' && !inQuote {
			if stmt := strings.TrimSpace(stripLeadingComments(b.String())); stmt != "" {
				stmts = append(stmts, stmt)
			}
			b.Reset()
			continue
		}
		b.WriteByte(c)
	}
	if stmt := strings.TrimSpace(stripLeadingComments(b.String())); stmt != "" {
		stmts = append(stmts, stmt)
	}
	return stmts
}

// stripLeadingComments drops full-line -- comments that sit between
// statements. Comments inside a statement are left for SQLite.
func stripLeadingComments(stmt string) string {
	lines := strings.Split(stmt, "\n")
	start := 0
	for start < len(lines) {
		trimmed := strings.TrimSpace(lines[start])
		if trimmed != "" && !strings.HasPrefix(trimmed, "--") {
			break
		}
		start++
	}
	return strings.Join(lines[start:], "\n")
}
