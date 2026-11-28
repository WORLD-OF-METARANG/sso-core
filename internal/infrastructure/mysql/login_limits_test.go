package mysql_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/application"
	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/infrastructure/mysql/mysqltest"
)

func TestFailedLoginWindowIsolationAndSuccessfulClear(t *testing.T) {
	store := mysqltest.Open(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	key := "member@example.com\x00192.0.2.1"
	reserve := func(key string, at time.Time) application.FinishLoginAttempt {
		t.Helper()
		finish, retry, err := store.ReserveLoginAttempt(ctx, key, at)
		if err != nil || retry != 0 || finish == nil {
			t.Fatalf("reservation rejected: retry=%v err=%v", retry, err)
		}
		return finish
	}
	finish := func(at time.Time, attempt application.FinishLoginAttempt, outcome application.LoginAttemptOutcome) {
		t.Helper()
		if err := attempt(ctx, at, outcome); err != nil {
			t.Fatal(err)
		}
	}

	for range 5 {
		finish(now, reserve(key, now), application.LoginAttemptFailed)
	}
	if attempt, retry, err := store.ReserveLoginAttempt(ctx, key, now.Add(10*time.Second)); err != nil || retry != 50*time.Second || attempt != nil {
		t.Fatalf("fifth failure did not lock remaining window: %v %v", retry, err)
	}
	for _, other := range []string{"other@example.com\x00192.0.2.1", "member@example.com\x00192.0.2.2"} {
		reserve(other, now)
	}

	now = now.Add(time.Minute)
	success, lateFailure, lateAbort := reserve(key, now), reserve(key, now), reserve(key, now)
	finish(now, success, application.LoginAttemptSucceeded)
	finish(now, lateFailure, application.LoginAttemptFailed)
	// Reopen at the same timestamp to exercise generation identity.
	for range 5 {
		finish(now, reserve(key, now), application.LoginAttemptFailed)
	}
	finish(now, lateAbort, application.LoginAttemptAborted)
	if attempt, retry, err := store.ReserveLoginAttempt(ctx, key, now); err != nil || retry != time.Minute || attempt != nil {
		t.Fatalf("stale completion changed the new window: %v %v", retry, err)
	}
}

func TestLoginAttemptReservationsEnforceConcurrentQuota(t *testing.T) {
	store := mysqltest.Open(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	const key = "member@example.com\x00192.0.2.1"
	const requests = 20
	admitted := make(chan application.FinishLoginAttempt, requests)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range requests {
		wg.Go(func() {
			<-start
			finish, retry, err := store.ReserveLoginAttempt(ctx, key, now)
			switch {
			case err != nil:
				t.Errorf("reserve login attempt: %v", err)
			case finish != nil && retry == 0:
				admitted <- finish
			case finish != nil || retry != time.Minute:
				t.Errorf("unexpected denied reservation: retry=%v", retry)
			}
		})
	}
	close(start)
	wg.Wait()
	if got := len(admitted); got != 5 {
		t.Fatalf("admitted %d attempts, want 5", got)
	}
	if err := (<-admitted)(ctx, now, application.LoginAttemptAborted); err != nil {
		t.Fatal(err)
	}
	if finish, retry, err := store.ReserveLoginAttempt(ctx, key, now); err != nil || retry != 0 || finish == nil {
		t.Fatalf("aborted attempt did not release its slot: %v %v", retry, err)
	}
}
