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
