package data

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/marcboeker/go-duckdb/v2"
)

type Store struct {
	db      *sql.DB
	dataDir string
}

func Open(ctx context.Context, dataDir string) (*Store, error) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		return nil, err
	}
	store := &Store{db: db, dataDir: dataDir}
	if err := store.validate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return s.db.QueryContext(ctx, query, args...)
}

func (s *Store) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return s.db.QueryRowContext(ctx, query, args...)
}

func (s *Store) Parquet(name string) string {
	return filepath.Join(s.dataDir, name)
}

func (s *Store) validate(ctx context.Context) error {
	for _, file := range parquetSchema {
		path := s.Parquet(file.Name)
		if _, err := os.Stat(path); err != nil {
			if file.Optional {
				continue
			}
			return fmt.Errorf("required parquet file %s: %w", file.Name, err)
		}

		rows, err := s.db.QueryContext(ctx, "DESCRIBE SELECT * FROM read_parquet(?)", path)
		if err != nil {
			return fmt.Errorf("describe %s: %w", file.Name, err)
		}
		columns := map[string]bool{}
		for rows.Next() {
			var name, typ, nullable, key, def, extra sql.NullString
			if err := rows.Scan(&name, &typ, &nullable, &key, &def, &extra); err != nil {
				_ = rows.Close()
				return fmt.Errorf("scan schema %s: %w", file.Name, err)
			}
			columns[strings.ToLower(name.String)] = true
		}
		if err := rows.Close(); err != nil {
			return err
		}
		for _, column := range file.Columns {
			if !columns[strings.ToLower(column)] {
				return fmt.Errorf("%s missing required column %s", file.Name, column)
			}
		}
	}
	return nil
}
