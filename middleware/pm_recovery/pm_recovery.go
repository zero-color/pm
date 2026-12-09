package pm_recovery

import (
	"context"
	"fmt"

	"cloud.google.com/go/pubsub/v2"
	"github.com/zero-color/pm"
)

// RecoveryHandlerFunc is a function that recovers from the panic `p`.
// The context can be used to extract metadata and context values.
type RecoveryHandlerFunc func(ctx context.Context, p any)

// SubscriptionInterceptor recovers from a panic in the message handling and returns it as an error,
// so that outer interceptors such as pm_autoack see the handling as failed.
func SubscriptionInterceptor(opts ...Option) pm.SubscriptionInterceptor {
	o := options{
		recoveryHandlerFunc: defaultRecoveryHandler,
	}
	for _, opt := range opts {
		opt(&o)
	}
	return func(_ *pm.SubscriptionInfo, next pm.MessageHandler) pm.MessageHandler {
		return func(ctx context.Context, m *pubsub.Message) (err error) {
			defer func() {
				if r := recover(); r != nil {
					o.recoveryHandlerFunc(ctx, r)
					err = fmt.Errorf("panic: %v", r)
				}
			}()
			return next(ctx, m)
		}
	}
}
