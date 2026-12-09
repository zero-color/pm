# pm

![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)
![Test Workflow](https://github.com/zero-color/pm/workflows/Test/badge.svg)
[![codecov](https://codecov.io/gh/zero-color/pm/branch/main/graph/badge.svg)](https://codecov.io/gh/zero-color/pm)
[![Go Report Card](https://goreportcard.com/badge/zero-color/pm)](https://goreportcard.com/report/zero-color/pm)

pm is a thin Cloud Pub/Sub client wrapper which lets you manage publishing / subscribing with pluggable middleware.

## Installation

```sh
go get -u github.com/zero-color/pm
```

## Example

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"github.com/zero-color/pm"
	"github.com/zero-color/pm/middleware/logging/pm_zap"
	"github.com/zero-color/pm/middleware/pm_attributes"
	"github.com/zero-color/pm/middleware/pm_autoack"
	"github.com/zero-color/pm/middleware/pm_recovery"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pubsubClient, err := pubsub.NewClient(ctx, "pm-example")
	if err != nil {
		logger.Fatal("initialize pubsub client failed", zap.Error(err))
	}
	defer pubsubClient.Close()

	publisher := pm.NewPublisher(
		pm.WithPublishInterceptor(
			pm_attributes.PublishInterceptor(map[string]string{"key": "value"}),
		),
	)

	subscriber := pm.NewSubscriber(
		pm.WithSubscriptionInterceptor(
			pm_zap.SubscriptionInterceptor(logger),
			pm_autoack.SubscriptionInterceptor(),
			pm_recovery.SubscriptionInterceptor(pm_recovery.WithDebugRecoveryHandler()),
		),
	)
	err = subscriber.HandleSubscriptionFuncMap(map[*pubsub.Subscriber]pm.MessageHandler{
		pubsubClient.Subscriber("example-topic-sub"): exampleSubscriptionHandler,
		pubsubClient.Subscriber("example-topic-batch-sub"): pm.NewBatchMessageHandler(exampleSubscriptionBatchHandler, pm.BatchMessageHandlerConfig{
			DelayThreshold:    100 * time.Millisecond,
			CountThreshold:    1000,
			ByteThreshold:     1e6,
			BufferedByteLimit: 1e8,
		}),
	})
	if err != nil {
		logger.Fatal("register subscription failed", zap.Error(err))
	}

	publisher.Publish(ctx, pubsubClient.Publisher("example-topic"), &pubsub.Message{Data: []byte("test")})

	// Run blocks until ctx is canceled by a signal.
	if err := subscriber.Run(ctx); err != nil {
		logger.Fatal("subscription failed", zap.Error(err))
	}
}

func exampleSubscriptionHandler(ctx context.Context, m *pubsub.Message) error {
	dataStr := string(m.Data)
	if dataStr == "panic" {
		panic("panic")
	}

	if dataStr == "error" {
		return errors.New("error")
	}

	fmt.Println(dataStr)
	return nil
}

func exampleSubscriptionBatchHandler(messages []*pubsub.Message) error {
	batchErr := make(pm.BatchError)
	for _, m := range messages {
		dataStr := string(m.Data)
		if dataStr == "error" {
			batchErr[m.ID] = errors.New("error")
		} else {
			fmt.Println(dataStr)
		}
	}
	if len(batchErr) == 0 {
		return nil
	}
	return batchErr
}
```

## Middlewares

### Core Middleware

pm comes equipped with an optional middleware packages named `pm_*`.

#### Publish interceptor

| interceptor                                                                                                | description                                                              |
|------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------|
| [Attributes](https://pkg.go.dev/github.com/zero-color/pm/middleware/pm_attributes#PublishInterceptor)          | Set custom attributes to all outgoing messages when publish              |

#### Subscription interceptor

| interceptor                                                                                                        | description                                                              |
|--------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------|
| [Auto Ack](https://pkg.go.dev/github.com/zero-color/pm/middleware/pm_autoack#SubscriptionInterceptor)                 | Ack automatically depending on if error is returned when subscribe       |
| [Effectively Once](https://pkg.go.dev/github.com/zero-color/pm/middleware/pm_effectively_once#SubscriptionInterceptor)| De-duplicate messages with the same de-duplicate key                     |
| [Logging - Zap](https://pkg.go.dev/github.com/zero-color/pm/middleware/logging/pm_zap#SubscriptionInterceptor)        | Emit an informative zap log when subscription processing finish          |
| [Logging - Logrus](https://pkg.go.dev/github.com/zero-color/pm/middleware/logging/pm_logrus#SubscriptionInterceptor) | Emit an informative logrus log when subscription processing finish       |
| [Logging - Slog](https://pkg.go.dev/github.com/zero-color/pm/middleware/logging/pm_slog#SubscriptionInterceptor)     | Emit an informative slog log when subscription processing finish         |
| [Recovery](https://pkg.go.dev/github.com/zero-color/pm/middleware/pm_recovery#SubscriptionInterceptor)                | Gracefully recover from panics and prints the stack trace when subscribe |

#### Custom Middleware

pm middleware is just wrapping publishing / subscribing process which means you can define your custom middleware as well.
- publish interceptor
```go
func MyPublishInterceptor(attrs map[string]string) pm.PublishInterceptor {
	return func (next pm.MessagePublisher) pm.MessagePublisher {
		return func (ctx context.Context, publisher *pubsub.Publisher, m *pubsub.Message) *pubsub.PublishResult {
			// do something before publishing 
			result := next(ctx, publisher, m)
			// do something after publishing 
			return result
		}
	}
}
```

- subscription interceptor
```go
func MySubscriptionInterceptor() pm.SubscriptionInterceptor {
	return func(_ *pm.SubscriptionInfo, next pm.MessageHandler) pm.MessageHandler {
		return func(ctx context.Context, m *pubsub.Message) error {
			// do something before subscribing 
			err := next(ctx, m) 
			// do something after subscribing 
			return err
		}
	}
}
```
