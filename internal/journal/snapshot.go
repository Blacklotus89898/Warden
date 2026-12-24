package journal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// SnapshotFile writes a complete copy of the journal at src to dst, which
// must not exist, checks the copy and returns its number of events. src is
// opened read-only (no schema statement runs), so it is safe beside a running
// Warden, even one of another version. The nightly backup job runs it
// (`warden -snapshot`); the Grove pattern.
func SnapshotFile(ctx context.Context, src, dst string) (int64, error) {
	if _, err := os.Stat(src); err != nil {
		return 0, err // sql.Open would create a missing file
	}
	if _, err := os.Lstat(dst); !errors.Is(err, os.ErrNotExist) {
		return 0, fmt.Errorf("%s already exists", dst)
	}
	db, err := sql.Open("sqlite", readOnlyURI(src))
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }() // read-only: nothing to flush
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `PRAGMA busy_timeout=5000`); err != nil {
		return 0, err
	}
	// VACUUM INTO takes a string literal, not a parameter: dst is quoted here.
	if _, err := db.ExecContext(ctx, `VACUUM INTO '`+strings.ReplaceAll(dst, "'", "''")+`'`); err != nil { //nolint:gosec // G202: no parameter form; dst is the operator's own flag, quoted
		_ = os.Remove(dst)
		return 0, fmt.Errorf("copy %s: %w", src, err)
	}
	n, err := checkCopy(ctx, dst)
	if err != nil {
		_ = os.Remove(dst)
		return 0, err
	}
	return n, nil
}

// readOnlyURI is a SQLite URI filename that opens path read-only.
func readOnlyURI(path string) string {
	p := filepath.ToSlash(path)
	if filepath.VolumeName(path) != "" {
		p = "/" + p // file:///C:/... on Windows
	}
	return (&url.URL{Scheme: "file", Path: p, RawQuery: "mode=ro"}).String()
}

// checkCopy checks a fresh copy without changing it: it passes the integrity
// check and has the events table.
func checkCopy(ctx context.Context, path string) (int64, error) {
	db, err := sql.Open("sqlite", readOnlyURI(path))
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }() // read-only: nothing to flush
	var ok string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check(1)`).Scan(&ok); err != nil {
		return 0, fmt.Errorf("the copy's integrity check did not run: %w", err)
	}
	if ok != "ok" {
		return 0, fmt.Errorf("the copy failed the integrity check: %s", ok)
	}
	var n int64
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events`).Scan(&n); err != nil {
		return 0, fmt.Errorf("the copy is not a journal: %w", err)
	}
	return n, nil
}
