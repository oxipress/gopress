// Package store reads a WordPress database.
package store

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"

	_ "github.com/go-sql-driver/mysql"
)

// Store is a WordPress database with its table prefix.
type Store struct {
	DB     *sql.DB
	Prefix string

	mu      sync.RWMutex
	options map[string]string
}

// Open connects and checks the connection.
func Open(dsn, prefix string) (*Store, error) {
	if !strings.Contains(dsn, "parseTime") {
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		dsn += sep + "charset=utf8mb4"
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(32)
	return &Store{DB: db, Prefix: prefix}, nil
}

// Close closes the pool.
func (s *Store) Close() error { return s.DB.Close() }

// T returns a prefixed table name.
func (s *Store) T(name string) string { return s.Prefix + name }

// Option is get_option() for scalar options (autoloaded ones are cached).
func (s *Store) Option(name string) (string, error) {
	s.mu.RLock()
	if s.options != nil {
		if v, ok := s.options[name]; ok {
			s.mu.RUnlock()
			return v, nil
		}
	}
	s.mu.RUnlock()
	var v string
	err := s.DB.QueryRow(fmt.Sprintf("SELECT option_value FROM %s WHERE option_name = ? LIMIT 1", s.T("options")), name).Scan(&v)
	if err == sql.ErrNoRows {
		v, err = "", nil
	}
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	if s.options == nil {
		s.options = map[string]string{}
	}
	s.options[name] = v
	s.mu.Unlock()
	return v, nil
}

// FlushOptions drops the option cache (after writes).
func (s *Store) FlushOptions() {
	s.mu.Lock()
	s.options = nil
	s.mu.Unlock()
}
