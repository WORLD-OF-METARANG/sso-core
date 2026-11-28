package httpapi

import (
	"context"
	"errors"
	"time"

	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/application"
	"github.com/iranpsc/SSO-Paradise-Supply-Chain-Go/internal/domain"
)

func (s *Server) reserveLoginAttempt(ctx context.Context, key string) (application.FinishLoginAttempt, time.Duration, error) {
	limiter, ok := s.auth.Accounts.(application.LoginAttemptLimiter)
	if !ok {
		return nil, 0, nil
	}
	return limiter.ReserveLoginAttempt(ctx, key, time.Now())
}

func finishLoginAttempt(ctx context.Context, finish application.FinishLoginAttempt, authErr error) error {
	if finish == nil {
		return nil
	}
	outcome := application.LoginAttemptAborted
	switch {
	case authErr == nil:
		outcome = application.LoginAttemptSucceeded
	case errors.Is(authErr, domain.ErrCredentials):
		outcome = application.LoginAttemptFailed
	}
	// A disconnected client still needs its reservation settled.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return finish(ctx, time.Now(), outcome)
}
