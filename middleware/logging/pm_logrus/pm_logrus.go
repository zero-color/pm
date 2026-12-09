// Package pm_logrus provides a logrus-based logging interceptor for pm subscriptions.
package pm_logrus

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"github.com/sirupsen/logrus"
	"github.com/zero-color/pm"
	pm_logging "github.com/zero-color/pm/middleware/logging"
)

type ctxLoggerKey struct{}

// Extract returns the logger entry stored in ctx by the interceptor,
// or an entry of the standard logger if there is none.
func Extract(ctx context.Context) *logrus.Entry {
	if l, ok := ctx.Value(ctxLoggerKey{}).(*logrus.Entry); ok {
		return l
	}
	return logrus.NewEntry(logrus.StandardLogger())
}

// ToContext returns a copy of ctx that stores entry.
func ToContext(ctx context.Context, entry *logrus.Entry) context.Context {
	return context.WithValue(ctx, ctxLoggerKey{}, entry)
}

// SubscriptionInterceptor returns a subscription interceptor that optionally logs the subscription process.
// The handler can get the logger entry, with fields about the message processing added, by Extract.
func SubscriptionInterceptor(logger *logrus.Logger, opts ...Option) pm.SubscriptionInterceptor {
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
			fields := logrus.Fields{
				"pubsub.start_time":      start.Format(time.RFC3339),
				"pubsub.subscription_id": info.SubscriptionID,
			}
			if d, ok := ctx.Deadline(); ok {
				fields["pubsub.deadline"] = d.Format(time.RFC3339)
			}
			ctx = ToContext(ctx, logger.WithFields(fields))

			err := next(ctx, m)
			if o.shouldLog(info, err) {
				o.messageProducer(ctx, fmt.Sprintf("finished processing message '%s'", m.ID), err, time.Since(start))
			}
			return err
		}
	}
}
