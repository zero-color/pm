// Package pm_slog provides a slog-based logging interceptor for pm subscriptions.
//
// Example usage:
//
//	import (
//		"log/slog"
//		"github.com/zero-color/pm"
//		"github.com/zero-color/pm/middleware/logging/pm_slog"
//	)
//
//	logger := slog.Default()
//	subscriber := pm.NewSubscriber(
//		pm.WithSubscriptionInterceptor(
//			pm_slog.SubscriptionInterceptor(logger),
//		),
//	)
package pm_slog

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"github.com/zero-color/pm"
	pm_logging "github.com/zero-color/pm/middleware/logging"
)

type ctxLoggerKey struct{}

// Extract returns the logger stored in ctx by the interceptor, or slog.Default() if there is none.
func Extract(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxLoggerKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}

// ToContext returns a copy of ctx that stores logger.
func ToContext(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxLoggerKey{}, logger)
}

// SubscriptionInterceptor returns a subscription interceptor that optionally logs the subscription process.
// The handler can get the logger, with attributes about the message processing added, by Extract.
func SubscriptionInterceptor(logger *slog.Logger, opts ...Option) pm.SubscriptionInterceptor {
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
			args := []any{"pubsub.start_time", start.Format(time.RFC3339)}
			if d, ok := ctx.Deadline(); ok {
				args = append(args, "pubsub.deadline", d.Format(time.RFC3339))
			}
			args = append(args, "pubsub.subscription_id", info.SubscriptionID)
			ctx = ToContext(ctx, logger.With(args...))

			err := next(ctx, m)
			if o.shouldLog(info, err) {
				o.messageProducer(ctx, fmt.Sprintf("finished processing message '%s'", m.ID), err, time.Since(start))
			}
			return err
		}
	}
}
