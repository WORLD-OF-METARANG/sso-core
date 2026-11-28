package cache

import (
	"context"
	"time"

	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/application"
)

func (s *Store) ReserveLoginAttempt(ctx context.Context, key string, now time.Time) (application.FinishLoginAttempt, time.Duration, error) {
	return s.DB.ReserveLoginAttempt(ctx, key, now)
}
