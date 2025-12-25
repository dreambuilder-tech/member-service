package caches

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type LoginAttempt struct {
	ctx     context.Context
	rds     redis.UniversalClient
	account string
	expired time.Duration
}

func NewLoginAttempt(ctx context.Context, rds redis.UniversalClient, account string, expired time.Duration) *LoginAttempt {
	return &LoginAttempt{
		ctx:     ctx,
		rds:     rds,
		account: account,
		expired: expired,
	}
}

func (w *LoginAttempt) key() string {
	return fmt.Sprintf("app:account:login:failed: %s", w.account)
}

func (w *LoginAttempt) Incr() (int, error) {
	r, err := w.rds.Incr(w.ctx, w.key()).Result()
	w.rds.Expire(w.ctx, w.key(), w.expired)
	return int(r), err
}

func (w *LoginAttempt) Remove() error {
	return w.rds.Del(w.ctx, w.key()).Err()
}
