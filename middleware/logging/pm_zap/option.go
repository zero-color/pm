package pm_zap

import (
	"context"
	"time"

	pm_logging "github.com/zero-color/pm/middleware/logging"
	"go.uber.org/zap"
)

type options struct {
	shouldLog       pm_logging.LogDecider
	messageProducer MessageProducer
}

// MessageProducer produces a user defined log message
type MessageProducer func(ctx context.Context, msg string, err error, duration time.Duration)

// DefaultMessageProducer writes the default message
func DefaultMessageProducer(ctx context.Context, msg string, err error, duration time.Duration) {
	logger := Extract(ctx)
	durationField := zap.Float32("pubsub.time_ms", pm_logging.DurationToMilliseconds(duration))
	if err != nil {
		logger.Error(msg, zap.Error(err), durationField)
	} else {
		logger.Info(msg, durationField)
	}
}

// Option configures the interceptor.
type Option func(*options)

// WithLogDecider customizes the function for deciding if the pm interceptor should log.
func WithLogDecider(f pm_logging.LogDecider) Option {
	return func(o *options) { o.shouldLog = f }
}

// WithMessageProducer customizes the function for logging.
func WithMessageProducer(f MessageProducer) Option {
	return func(o *options) { o.messageProducer = f }
}
