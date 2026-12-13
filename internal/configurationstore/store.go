// Package configurationstore implements the single-node Control Service SQLite store.
package configurationstore

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"

	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	_ "modernc.org/sqlite"
)

const applicationID = 0x55575043
const schemaVersion = 1
const codecVersion = 1

//go:embed schema.sql
var schema string

// Store owns the connection and the operating-system lock on the database file.
type Store struct {
	closed           bool
	mutex            sync.Mutex
	runtimeCommandMu sync.Mutex
	nativeRuntime    atomic.Pointer[nativeRuntimeOwner]
	runtimePermits   map[runtimeCommandIdentity]*RuntimeCommandPermit
	conn             *sql.Conn
	db               *sql.DB
	file             *os.File
	key              [32]byte
}

// Initialize creates and validates a new, exclusively created database.
func Initialize(ctx context.Context, path string) error {
	store, err := open(ctx, path, true, nil)
	if err != nil {
		return err
	}
	return store.Close()
}

// Open opens and validates an existing database under an exclusive process lock.
func Open(ctx context.Context, path string) (*Store, error) {
	return open(ctx, path, false, nil)
}

func open(ctx context.Context, path string, initialize bool, qualify func(*os.File) error) (_ *Store, resultErr error) {
	canonical, err := localPath(path, initialize)
	if err != nil {
		return nil, err
	}
	flags := os.O_RDWR
	if initialize {
		flags |= os.O_CREATE | os.O_EXCL
	}
	file, err := os.OpenFile(canonical, flags, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open configuration database: %w", err)
	}
	store := &Store{file: file}
	defer func() {
		if resultErr != nil {
			resultErr = errors.Join(resultErr, store.Close())
		}
	}()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("configuration database must be a regular file")
	}
	if err := lockFile(file); err != nil {
		return nil, fmt.Errorf("acquire configuration database ownership: %w", err)
	}
	if qualify != nil {
		if err := qualify(file); err != nil {
			return nil, err
		}
	}
	if !initialize {
		version, err := readHeaderVersion(file)
		if err != nil {
			return nil, err
		}
		if version == recoverySchemaVersion && qualify == nil {
			return nil, errOperationalStorageIdentity
		}
	}

	dsnPath := filepath.ToSlash(canonical)
	if runtime.GOOS == "windows" {
		dsnPath = "/" + dsnPath
	}
	dsn := url.URL{Scheme: "file", Path: dsnPath, RawQuery: "mode=rw"}
	store.db, err = sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	store.db.SetMaxOpenConns(1)
	store.conn, err = store.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	opened, err := os.Stat(canonical)
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, opened) {
		return nil, errors.New("configuration database changed while opening")
	}
	if qualify != nil {
		if err := qualify(file); err != nil {
			return nil, err
		}
	}
	if _, err := store.conn.ExecContext(ctx, "PRAGMA busy_timeout=1000; PRAGMA foreign_keys=ON; PRAGMA synchronous=EXTRA;"); err != nil {
		return nil, err
	}
	if err := store.prepareSchema(ctx, initialize); err != nil {
		return nil, err
	}
	if _, err := rand.Read(store.key[:]); err != nil {
		return nil, fmt.Errorf("create ETag namespace: %w", err)
	}
	return store, nil
}

func localPath(path string, initialize bool) (string, error) {
	if !filepath.IsAbs(path) {
		return "", errors.New("UWP_STORAGE_PATH must name an absolute local database path")
	}
	if runtime.GOOS == "windows" {
		volume := filepath.VolumeName(path)
		if len(volume) != 2 || volume[1] != ':' || strings.Contains(path[len(volume):], ":") {
			return "", errors.New("UWP_STORAGE_PATH must use a local drive without an alternate data stream")
		}
	}
	path = filepath.Clean(path)
	if initialize {
		dir, err := filepath.EvalSymlinks(filepath.Dir(path))
		if err != nil {
			return "", fmt.Errorf("resolve database directory: %w", err)
		}
		path = filepath.Join(dir, filepath.Base(path))
		if runtime.GOOS == "windows" && len(filepath.VolumeName(path)) != 2 {
			return "", errors.New("configuration database resolves outside a local drive")
		}
		return path, nil
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("resolve configuration database: %w", err)
	}
	if runtime.GOOS == "windows" && len(filepath.VolumeName(resolved)) != 2 {
		return "", errors.New("configuration database resolves outside a local drive")
	}
	return resolved, nil
}

func readHeaderVersion(file *os.File) (int, error) {
	var header [100]byte
	if _, err := file.ReadAt(header[:], 0); err != nil {
		return 0, fmt.Errorf("read configuration database header: %w", err)
	}
	if !bytes.Equal(header[:16], []byte("SQLite format 3\x00")) || binary.BigEndian.Uint32(header[68:72]) != applicationID {
		return 0, errors.New("file is not a UWP configuration database")
	}
	version := binary.BigEndian.Uint32(header[60:64])
	switch version {
	case schemaVersion, operatorSchemaVersion, runtimeSchemaVersion, recoverySchemaVersion:
		return int(version), nil
	default:
		return 0, fmt.Errorf("unsupported configuration database schema %d", version)
	}
}

func (s *Store) prepareSchema(ctx context.Context, initialize bool) error {
	var journal string
	if err := s.conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil {
		return err
	}
	if journal != "delete" {
		return fmt.Errorf("unsupported configuration database journal mode %q", journal)
	}

	return inTransaction(ctx, s, func(tx *sql.Tx) error {
		settings := []struct {
			pragma string
			want   int
		}{
			{"foreign_keys", 1},
			{"synchronous", 3},
			{"busy_timeout", 1000},
		}
		for _, setting := range settings {
			var actual int
			if err := tx.QueryRowContext(ctx, "PRAGMA "+setting.pragma).Scan(&actual); err != nil {
				return err
			}
			if actual != setting.want {
				return fmt.Errorf("configuration database setting %s: got %d, want %d", setting.pragma, actual, setting.want)
			}
		}
		if initialize {
			if _, err := tx.ExecContext(ctx, schema); err != nil {
				return fmt.Errorf("initialize configuration schema: %w", err)
			}
		}
		if err := checkSchema(ctx, tx); err != nil {
			return err
		}
		var codec int
		if err := tx.QueryRowContext(ctx, "SELECT codec_version FROM store_metadata WHERE id=1").Scan(&codec); err != nil {
			return fmt.Errorf("read configuration codec version: %w", err)
		}
		if codec != codecVersion {
			return fmt.Errorf("unsupported configuration codec version %d", codec)
		}
		var integrity string
		if err := tx.QueryRowContext(ctx, "PRAGMA integrity_check(1)").Scan(&integrity); err != nil {
			return err
		}
		if integrity != "ok" {
			return errors.New("configuration database failed integrity_check")
		}
		return checkForeignKeys(ctx, tx)
	})
}

func checkForeignKeys(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() {
		return errors.New("configuration database has broken parent references")
	}
	return rows.Err()
}

func inTransaction(ctx context.Context, s *Store, fn func(*sql.Tx) error) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.closed {
		return sql.ErrConnDone
	}
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Close releases the database connection before releasing file ownership.
func (s *Store) Close() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	var err error
	if s.conn != nil {
		err = s.conn.Close()
	}
	if s.db != nil {
		err = errors.Join(err, s.db.Close())
	}
	return errors.Join(err, s.file.Close())
}
