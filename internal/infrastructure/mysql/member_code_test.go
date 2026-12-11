package mysql_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/domain"
	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/infrastructure/mysql"
	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/infrastructure/mysql/mysqltest"
)

func TestMemberCodeMigrationStartsAfterLatestUserCode(t *testing.T) {
	store := mysqltest.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()

	raw := rawDB(t, store.DSN())

	if _, err := raw.Exec(`INSERT INTO users(name,email,code,created_at,updated_at) VALUES
		('User 1','u1@example.com','hm-2000785',?,?),
		('User 2','u2@example.com','hm-2000786',?,?)`,
		now.Format("2006-01-02 15:04:05.000000"), now.Format("2006-01-02 15:04:05.000000"),
		now.Format("2006-01-02 15:04:05.000000"), now.Format("2006-01-02 15:04:05.000000")); err != nil {
		t.Fatal(err)
	}

	if _, err := raw.Exec(`UPDATE code_sequence SET value=1999999 WHERE id=1; DELETE FROM schema_migrations WHERE version=16`); err != nil {
		t.Fatal(err)
	}
	if err := mysql.Migrate(ctx, raw); err != nil {
		t.Fatal(err)
	}

	u, err := store.CreateWalletUser(ctx, "0x1111111111111111111111111111111111111111", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if u.Code == nil || *u.Code != "hm-2000787" {
		t.Fatalf("unexpected next code: got %#v want %q", u.Code, "hm-2000787")
	}
}

func TestConcurrentMemberCodeAllocation(t *testing.T) {
	store := mysqltest.Open(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	now := time.Now().UTC()

	const registrations = 8
	const wallets = 4
	const attempts = registrations + wallets + 1
	users := make([]domain.User, registrations)
	for i := range users {
		user, err := store.Create(ctx, domain.User{
			Name: "Member", Email: fmt.Sprintf("member%d@example.com", i), CreatedAt: now,
		})
		if err != nil {
			t.Fatal(err)
		}
		users[i] = user
	}

	type result struct {
		user domain.User
		err  error
	}
	start := make(chan struct{})
	results := make(chan result, attempts)
	for _, user := range users {
		go func() {
			<-start
			if err := store.VerifySignedEmail(ctx, user.ID, user.Email, now); err != nil {
				results <- result{err: err}
				return
			}
			verified, err := store.ByID(ctx, user.ID)
			results <- result{user: verified, err: err}
		}()
	}
	for i := range wallets + 1 {
		// Two requests claim the same address. Both should return its owner.
		address := fmt.Sprintf("0x%040x", i%wallets+1)
		go func() {
			<-start
			user, err := store.CreateWalletUser(ctx, address, now)
			results <- result{user: user, err: err}
		}()
	}
	close(start)

	codes := make(map[string]int64)
	for range attempts {
		outcome := <-results
		if outcome.err != nil {
			t.Errorf("allocation failed: %v", outcome.err)
			continue
		}
		if outcome.user.Code == nil || outcome.user.EmailVerifiedAt == nil {
			t.Errorf("user %d is missing a code or verification timestamp", outcome.user.ID)
			continue
		}
		code := *outcome.user.Code
		if owner, ok := codes[code]; ok && owner != outcome.user.ID {
			t.Errorf("code %s returned for users %d and %d", code, owner, outcome.user.ID)
		}
		codes[code] = outcome.user.ID
	}
	if len(codes) != registrations+wallets {
		t.Errorf("got %d distinct codes, want %d", len(codes), registrations+wallets)
	}
	for i := range registrations + wallets {
		code := fmt.Sprintf("hm-%d", 2000000+i)
		if _, ok := codes[code]; !ok {
			t.Errorf("expected allocated code %s", code)
		}
	}
}

func TestEmailReverificationKeepsCodeWithoutAdvancingSequence(t *testing.T) {
	store := mysqltest.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	user, err := store.Create(ctx, domain.User{Name: "Member", Email: "first@example.com", CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.VerifySignedEmail(ctx, user.ID, user.Email, now); err != nil {
		t.Fatal(err)
	}

	for _, method := range []string{"signed", "token"} {
		t.Run(method, func(t *testing.T) {
			email := method + "@example.com"
			updated, err := store.UpdateIdentity(ctx, user.ID, user.Name, email)
			if err != nil || updated.EmailVerifiedAt != nil {
				t.Fatalf("email change must clear verification: %v", err)
			}
			if method == "signed" {
				err = store.VerifySignedEmail(ctx, user.ID, email, now)
			} else {
				const hash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
				if err := store.SaveAction(ctx, user.ID, "verify", hash, email, now.Add(time.Hour)); err != nil {
					t.Fatal(err)
				}
				err = store.VerifyEmail(ctx, user.ID, hash, now)
			}
			if err != nil {
				t.Fatal(err)
			}
			verified, err := store.ByID(ctx, user.ID)
			if err != nil || verified.EmailVerifiedAt == nil || verified.Code == nil || *verified.Code != "hm-2000000" {
				t.Fatalf("expected verified user with original code: %+v, %v", verified, err)
			}
		})
	}

	wallet, err := store.CreateWalletUser(ctx, "0x1111111111111111111111111111111111111111", now)
	if err != nil || wallet.Code == nil || *wallet.Code != "hm-2000001" {
		t.Fatalf("expected next code after re-verifications to be hm-2000001: %+v, %v", wallet, err)
	}
}
