package journal

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

// KindPruned records one retention run.
const KindPruned = "journal.pruned"

// Pruned is what one retention run deleted.
type Pruned struct {
	Cutoff string `json:"cutoff"`
	Events int64  `json:"events"`
	Seen   int64  `json:"seen"`
}

// keep matches the rows the delete trigger protects, so the DELETE skips them
// instead of aborting on the first one.
const keep = `kind IN ('operator.diagnosis', 'journal.pruned') OR kind LIKE 'fix.%'
	OR (ref != '' AND ref IN (SELECT ref FROM events WHERE kind = 'operator.diagnosis' OR kind LIKE 'fix.%'))`

// Prune deletes routine events and dedup keys older than before, in one
// transaction, and journals what it deleted. Diagnoses, fix records and their
// investigations are kept (the database refuses them anyway).
func (j *Journal) Prune(ctx context.Context, before time.Time) (Pruned, error) {
	p := Pruned{Cutoff: before.UTC().Format(time.RFC3339Nano)}
	tx, err := j.db.BeginTx(ctx, nil)
	if err != nil {
		return p, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `INSERT INTO prune_gate (cutoff) VALUES (?)`, p.Cutoff); err != nil {
		return p, err
	}
	sel := `FROM events WHERE ts < ? AND NOT (` + keep + `)`
	if _, err := tx.ExecContext(ctx, `INSERT INTO pruned_counts (kind, n) SELECT kind, COUNT(*) `+sel+` GROUP BY kind
		ON CONFLICT(kind) DO UPDATE SET n = n + excluded.n`, p.Cutoff); err != nil {
		return p, err
	}
	res, err := tx.ExecContext(ctx, `DELETE `+sel, p.Cutoff)
	if err != nil {
		return p, err
	}
	p.Events, _ = res.RowsAffected()
	res, err = tx.ExecContext(ctx, `DELETE FROM seen WHERE ts < ?`, before.UTC().Format(time.RFC3339))
	if err != nil {
		return p, err
	}
	p.Seen, _ = res.RowsAffected()
	if _, err := tx.ExecContext(ctx, `DELETE FROM prune_gate`); err != nil {
		return p, err
	}
	if err := tx.Commit(); err != nil {
		return p, err
	}
	_, err = j.Append(ctx, KindPruned, "", p)
	return p, err
}

// RetentionDays parses WARDEN_RETENTION_DAYS: empty or 0 keeps everything.
func RetentionDays(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("WARDEN_RETENTION_DAYS=%q: want a whole number of days, 0 = keep everything", s)
	}
	return n, nil
}

// RunRetention prunes events older than days at start and then every 24h,
// until ctx ends. days <= 0 does nothing.
func RunRetention(ctx context.Context, j *Journal, days int, log *slog.Logger) {
	if days <= 0 {
		return
	}
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		p, err := j.Prune(ctx, time.Now().Add(-time.Duration(days)*24*time.Hour))
		if err != nil {
			log.Error("journal retention", "err", err)
		} else {
			log.Info("journal retention", "days", days, "events", p.Events, "seen", p.Seen)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
