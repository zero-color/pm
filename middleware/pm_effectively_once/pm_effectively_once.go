package pm_effectively_once

import (
	"context"

	"cloud.google.com/go/pubsub/v2"
	"github.com/zero-color/pm"
)

// Mutexer runs f at most once successfully per de-duplicate key.
type Mutexer interface {
	RunInTx(ctx context.Context, deduplicateKey string, f func() error) error
}

// SubscriptionInterceptor processes only the first message with a given de-duplicate key and discards the others.
// The de-duplicate key is read from the DefaultDeduplicateKey attribute (see WithCustomDeduplicateKey),
// falling back to the message ID when the attribute isn't set.
//
//	// publisher
//	publisher.Publish(ctx, &pubsub.Message{
//		Data:       []byte("something"),
//		Attributes: map[string]string{pm_effectively_once.DefaultDeduplicateKey: "unique-key"},
//	})
//
//	// subscriber
//	subscriber := pm.NewSubscriber(
//		pm.WithSubscriptionInterceptor(
//			pm_effectively_once.SubscriptionInterceptor(pm_effectively_once.NewRedisMutexer(redisClient, "dedup", time.Hour)),
//		),
//	)
func SubscriptionInterceptor(mutexer Mutexer, opts ...Option) pm.SubscriptionInterceptor {
	o := options{
		deduplicateKey: DefaultDeduplicateKey,
	}
	for _, opt := range opts {
		opt(&o)
	}
	return func(_ *pm.SubscriptionInfo, next pm.MessageHandler) pm.MessageHandler {
		return func(ctx context.Context, m *pubsub.Message) error {
			deduplicateKey := m.ID
			// when we find the deduplicateKey in the attributes, we prioritise it.
			if keyInAttrs, ok := m.Attributes[o.deduplicateKey]; ok {
				deduplicateKey = keyInAttrs
			}
			return mutexer.RunInTx(ctx, deduplicateKey, func() error {
				return next(ctx, m)
			})
		}
	}
}
