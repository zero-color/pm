// Package pm_zap provides a zap-based logging interceptor for pm subscriptions.
package pm_zap

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"github.com/zero-color/pm"
	pm_logging "github.com/zero-color/pm/middleware/logging"
	"go.uber.org/zap"
)

type ctxLoggerKey struct{}

// Extract returns the logger stored in ctx by the interceptor, or zap.L() if there is none.
func Extract(ctx context.Context) *zap.Logger {
	if l, ok := ctx.Value(ctxLoggerKey{}).(*zap.Logger); ok {
		return l
	}
	return zap.L()
}

// ToContext returns a copy of ctx that stores logger.
func ToContext(ctx context.Context, logger *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxLoggerKey{}, logger)
}

// SubscriptionInterceptor returns a subscription interceptor that optionally logs the subscription process.
// The handler can get the logger, with fields about the message processing added, by Extract.
func SubscriptionInterceptor(logger *zap.Logger, opts ...Option) pm.SubscriptionInterceptor {
	o := options{
		shouldLog:       pm_logging.DefaultLogDecider,
		messageProducer: DefaultMessageProducer,
	}
	for _, opt := range opts {
		opt(&o)
	}

	return func(info *pm.SubscriptionInfo, next pm.MessageHandler) pm.MessageHandler {
		return func(ctx context.Context, m *pubsub.Message) error {
			start := time.Now()
			fields := []zap.Field{zap.String("pubsub.start_time", start.Format(time.RFC3339))}
			if d, ok := ctx.Deadline(); ok {
				fields = append(fields, zap.String("pubsub.deadline", d.Format(time.RFC3339)))
			}
			fields = append(fields, zap.String("pubsub.subscription_id", info.SubscriptionID))
			ctx = ToContext(ctx, logger.With(fields...))

			err := next(ctx, m)
			if o.shouldLog(info, err) {
				o.messageProducer(ctx, fmt.Sprintf("finished processing message '%s'", m.ID), err, time.Since(start))
			}
			return err
		}
	}
}
