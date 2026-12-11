package mysql

import (
	"context"
	"crypto/rand"
	"database/sql"
	"time"

	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/application"
)

const loginAttemptLimit = 5
const loginAttemptWindow = time.Minute

func migrateLoginAttempts(ctx context.Context, conn *sql.Conn) error {
	var applied int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version=15`).Scan(&applied); err != nil {
		return err
	}
	if applied != 0 {
		return migrateMemberCodeSequence(ctx, conn)
	}
	var exists int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='rate_limits' AND column_name='login_generation'`).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		if _, err := conn.ExecContext(ctx, `ALTER TABLE rate_limits ADD COLUMN login_generation BINARY(16) NULL`); err != nil {
			return err
		}
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(15,?)`, stamp(time.Now())); err != nil {
		return err
	}
	return migrateMemberCodeSequence(ctx, conn)
}

func (s *Store) ReserveLoginAttempt(ctx context.Context, key string, now time.Time) (application.FinishLoginAttempt, time.Duration, error) {
	hash := application.Digest("login:" + key)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	// The upsert takes the row lock even when two requests create a window together.
	if _, err := tx.ExecContext(ctx, `INSERT INTO rate_limits(peer_hash,window_start) VALUES(?,?) ON DUPLICATE KEY UPDATE peer_hash=peer_hash`, hash, stamp(now)); err != nil {
		return nil, 0, err
	}

	var start time.Time
	var count int
	var generation []byte
	if err := tx.QueryRowContext(ctx, `SELECT window_start,request_count,login_generation FROM rate_limits WHERE peer_hash=? FOR UPDATE`, hash).Scan(&start, &count, &generation); err != nil {
		return nil, 0, err
	}
	if count == 0 || !start.Add(loginAttemptWindow).After(now) {
		start, count, generation = now, 0, nil
	}
	if count >= loginAttemptLimit {
		return nil, start.Add(loginAttemptWindow).Sub(now), nil
	}
	if generation == nil {
		generation = make([]byte, 16)
		if _, err := rand.Read(generation); err != nil {
			return nil, 0, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE rate_limits SET window_start=?,request_count=?,login_generation=? WHERE peer_hash=?`, stamp(start), count+1, generation, hash); err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	finish := func(ctx context.Context, finishedAt time.Time, outcome application.LoginAttemptOutcome) error {
		// A credential failure already occupies its slot. Other outcomes only
		// affect the generation that admitted the attempt.
		switch outcome {
		case application.LoginAttemptSucceeded:
			_, err := s.db.ExecContext(ctx, `DELETE FROM rate_limits WHERE peer_hash=? AND login_generation=? AND window_start>?`, hash, generation, stamp(finishedAt.Add(-loginAttemptWindow)))
			return err
		case application.LoginAttemptAborted:
			_, err := s.db.ExecContext(ctx, `UPDATE rate_limits SET request_count=request_count-1 WHERE peer_hash=? AND login_generation=? AND window_start>? AND request_count>0`, hash, generation, stamp(finishedAt.Add(-loginAttemptWindow)))
			return err
		default:
			return nil
		}
	}
	return finish, 0, nil
}
