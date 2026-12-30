package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/leonid6372/docs-service/pkg/errs"
)

const cleanupLockKey int64 = 1001

type Locker struct {
	pool *pgxpool.Pool
}

func NewLocker(pool *pgxpool.Pool) *Locker {
	return &Locker{pool: pool}
}

// DoWithLock skips this run if another replica is doing.
func (l *Locker) DoWithLock(ctx context.Context, do func()) (err error) {
	conn, err := l.pool.Acquire(ctx)
	if err != nil {
		return errs.NewStack(err)
	}
	defer conn.Release()

	var locked bool
	if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", cleanupLockKey).Scan(&locked); err != nil {
		_ = conn.Conn().Close(ctx)
		return errs.NewStack(err)
	}
	if !locked {
		return nil
	}

	defer func() {
		// Shutdown can cancel ctx while the session still owns the lock.
		unlockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		var unlocked bool
		err = conn.QueryRow(unlockCtx, "SELECT pg_advisory_unlock($1)", cleanupLockKey).Scan(&unlocked)
		if err == nil && !unlocked {
			err = errs.NewStack(ErrDidNotOwnLock)
		}
		if err != nil {
			_ = conn.Conn().Close(unlockCtx)
			err = errs.NewStack(err)
		}
	}()

	do()

	return nil
}
