package mysql

import (
	"context"
	"database/sql"
	"time"
)

func migrateMemberCodeFloor(ctx context.Context, conn *sql.Conn) error {
	var count int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version=11`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return migrateArchiveNames(ctx, conn)
	}
	// Correct only the old unused starting value. Allocated codes are preserved.
	if _, err := conn.ExecContext(ctx, `UPDATE code_sequence SET value=1999999 WHERE id=1 AND value=2000000 AND NOT EXISTS(SELECT 1 FROM users WHERE code IS NOT NULL)`); err != nil {
		return err
	}
	_, err := conn.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(11,?)`, stamp(time.Now()))
	if err != nil {
		return err
	}
	return migrateArchiveNames(ctx, conn)
}

func migrateMemberCodeSequence(ctx context.Context, conn *sql.Conn) error {
	var applied int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version=16`).Scan(&applied); err != nil || applied != 0 {
		return err
	}
	// Existing installations may have assigned codes above the stored counter.
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO code_sequence(id,value) VALUES(1,1999999)`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE code_sequence
		SET value=GREATEST(value,1999999,COALESCE(
			(SELECT MAX(CAST(SUBSTRING(code,4) AS UNSIGNED)) FROM users WHERE code REGEXP '^hm-[0-9]+$'),0))
		WHERE id=1`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(16,?)`, stamp(time.Now())); err != nil {
		return err
	}
	return tx.Commit()
}
