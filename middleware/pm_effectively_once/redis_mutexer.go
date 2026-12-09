package pm_effectively_once

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisMutexer struct {
	redisClient  redis.UniversalClient
	keyPrefix    string
	lockDuration time.Duration
}

// NewRedisMutexer returns a Mutexer that records processed keys in Redis for lockDuration.
func NewRedisMutexer(redisClient redis.UniversalClient, keyPrefix string, lockDuration time.Duration) Mutexer {
	return &redisMutexer{
		redisClient:  redisClient,
		keyPrefix:    keyPrefix,
		lockDuration: lockDuration,
	}
}

func (d *redisMutexer) RunInTx(ctx context.Context, deduplicateKey string, f func() error) error {
	key := d.keyPrefix + ":" + deduplicateKey
	return d.redisClient.Watch(ctx, func(tx *redis.Tx) error {
		err := tx.Get(ctx, key).Err()
		if err == nil {
			// the event already processed
			return nil
		}
		if !errors.Is(err, redis.Nil) {
			return err
		}
		_, err = tx.TxPipelined(ctx, func(p redis.Pipeliner) error {
			if err := p.Set(ctx, key, true, d.lockDuration).Err(); err != nil {
				return err
			}
			return f()
		})
		return err
	}, key)
}
