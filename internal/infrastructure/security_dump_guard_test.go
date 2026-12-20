package infrastructure_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const maxSchemaSQLBytes = 100 * 1024

var approvedSQLDirs = []string{
	"internal/infrastructure/mysql/",
	"internal/infrastructure/mysql/migrations/",
	"internal/infrastructure/sqlite/",
	"migrations/",
	"database/migrations/",
}

var canonicalSchemaFiles = []string{
	"internal/infrastructure/mysql/features.sql",
	"internal/infrastructure/mysql/legacy_sessions.sql",
	"internal/infrastructure/mysql/migrations/001_features.sql",
	"internal/infrastructure/mysql/migrations/001_schema.sql",
	"internal/infrastructure/mysql/oauth.sql",
	"internal/infrastructure/mysql/operations.sql",
	"internal/infrastructure/mysql/schema.sql",
	"internal/infrastructure/sqlite/features.sql",
	"internal/infrastructure/sqlite/schema.sql",
}

var forbiddenDumpSuffixes = []string{
	".sql.gz",
	".sql.bz2",
	".sql.xz",
	".dump",
	".bak",
}

var sensitiveInsertPattern = regexp.MustCompile(
	"(?i)INSERT\\s+INTO\\s+[`\"']?(?:mysql\\.)?(?:users|user|personal_infos|oauth_clients|oauth_access_tokens|oauth_refresh_tokens|sessions|mail_outbox)[`\"']?",
)

var dumpHeaderPattern = regexp.MustCompile(
	"(?i)(?:--\\s*MySQL\\s+dump|mysqldump\\s+--all-databases|Host:.*Database:)",
)

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("resolve working directory: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not locate repository root containing go.mod")
		}
		dir = parent
	}
}

func isApprovedSQLPath(relSlash string) bool {
	for _, prefix := range approvedSQLDirs {
		if strings.HasPrefix(relSlash, prefix) && !strings.Contains(strings.TrimPrefix(relSlash, prefix), "/") {
			return true
		}
	}
	return false
}

func validateRepositoryFile(relSlash string, size int64, content []byte) string {
	lower := strings.ToLower(relSlash)
	for _, suffix := range forbiddenDumpSuffixes {
		if strings.HasSuffix(lower, suffix) {
			return "forbidden database dump or backup archive tracked in repository: " + relSlash
		}
	}
	if strings.HasSuffix(lower, ".sql") {
		if !isApprovedSQLPath(relSlash) {
			return "unapproved SQL file outside allowed DDL schema/migration directories: " + relSlash
		}
		if size > maxSchemaSQLBytes {
			return "SQL file exceeds 100 KB DDL schema size guard: " + relSlash
		}
		if dumpHeaderPattern.Match(content) {
			return "database dump header detected in SQL file: " + relSlash
		}
		if sensitiveInsertPattern.Match(content) {
			return "bulk credential/PII INSERT statement detected in SQL file: " + relSlash
		}
	}
	return ""
}

func TestRepositoryContainsNoDatabaseDumps(t *testing.T) {
	root := findRepoRoot(t)

	for _, rel := range canonicalSchemaFiles {
		full := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(full)
		if err != nil {
			t.Fatalf("required canonical DDL schema file missing (%s): %v", rel, err)
		}
		if info.Size() == 0 {
			t.Fatalf("required canonical DDL schema file is empty: %s", rel)
		}
	}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			switch relSlash {
			case ".git", "var", ".local-run", "node_modules", "vendor":
				return filepath.SkipDir
			}
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		lower := strings.ToLower(relSlash)
		var content []byte
		if strings.HasSuffix(lower, ".sql") && info.Size() <= maxSchemaSQLBytes {
			content, err = os.ReadFile(path)
			if err != nil {
				return err
			}
		}

		if violation := validateRepositoryFile(relSlash, info.Size(), content); violation != "" {
			t.Errorf("SEC-SSO-01 dump guard violation: %s", violation)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk repository: %v", err)
	}
}

func TestDumpGuardDetectsForbiddenArtifacts(t *testing.T) {
	cases := []struct {
		name    string
		path    string
		size    int64
		content string
		wantErr bool
	}{
		{
			name:    "root mysql dump sql",
			path:    "mysql_backup_2026-11-06_10-21-27.sql",
			size:    4096,
			content: "-- MySQL dump 10.13",
			wantErr: true,
		},
		{
			name:    "compressed sql archive",
			path:    "ssogo-backup.sql.gz",
			size:    2048,
			content: "",
			wantErr: true,
		},
		{
			name:    "sensitive insert inside approved dir",
			path:    "internal/infrastructure/mysql/schema.sql",
			size:    128,
			content: "INSERT INTO `oauth_clients` VALUES (1, 'placeholder');",
			wantErr: true,
		},
		{
			name:    "oversized sql inside approved dir",
			path:    "internal/infrastructure/mysql/schema.sql",
			size:    maxSchemaSQLBytes + 1,
			content: "CREATE TABLE t (id INT);",
			wantErr: true,
		},
		{
			name:    "valid canonical ddl schema",
			path:    "internal/infrastructure/mysql/schema.sql",
			size:    2048,
			content: "CREATE TABLE IF NOT EXISTS users (id BIGINT PRIMARY KEY);",
			wantErr: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := validateRepositoryFile(tc.path, tc.size, []byte(tc.content))
			if tc.wantErr && msg == "" {
				t.Fatalf("expected dump guard violation for %s, got none", tc.path)
			}
			if !tc.wantErr && msg != "" {
				t.Fatalf("expected clean pass for %s, got violation: %s", tc.path, msg)
			}
		})
	}
}
