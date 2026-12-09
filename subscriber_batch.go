package pm

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"cloud.google.com/go/pubsub/v2"
	pb "cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"google.golang.org/api/support/bundler"
	"google.golang.org/protobuf/proto"
)

// BatchError reports errors for individual messages of a batch, keyed by message ID.
// Messages without an entry are treated as successfully processed.
type BatchError map[string]error

func (b BatchError) Error() string {
	errStrings := make([]string, 0, len(b))
	for _, messageID := range slices.Sorted(maps.Keys(b)) {
		errStrings = append(errStrings, fmt.Sprintf("%s for message '%s'", b[messageID], messageID))
	}
	return strings.Join(errStrings, ", ")
}

// MessageBatchHandler handles a batch of messages.
// A non-nil error fails every message of the batch; return BatchError to fail individual messages.
type MessageBatchHandler func(messages []*pubsub.Message) error

// BatchMessageHandlerConfig configures batching. Zero fields take their value from DefaultMessageBatchHandlerConfig.
type BatchMessageHandlerConfig struct {
	// Process a non-empty batch after this delay has passed.
	DelayThreshold time.Duration

	// Process a batch when it has this many messages.
	CountThreshold int

	// Process a batch when its size in bytes reaches this value.
	ByteThreshold int

	// The number of batches processed concurrently.
	NumGoroutines int

	// The maximum size in bytes of messages waiting to be processed.
	BufferedByteLimit int
}

// DefaultMessageBatchHandlerConfig holds the defaults for zero fields of BatchMessageHandlerConfig.
var DefaultMessageBatchHandlerConfig = BatchMessageHandlerConfig{
	DelayThreshold: 10 * time.Millisecond,
	CountThreshold: 100,
	ByteThreshold:  1e6, // 1MB
	NumGoroutines:  10,
	// By default, limit the bundler to 10 times the max msg size. The number 10 is
	// chosen as a reasonable amount of messages in the worst case whilst still
	// capping the number to a low enough value to not OOM users.
	BufferedByteLimit: 10 * pubsub.MaxPublishRequestBytes,
}

type bundledMessage struct {
	msg *pubsub.Message
	err chan error
}

// NewBatchMessageHandler returns a MessageHandler that groups messages into batches handled by handler.
// Each message's handling returns once the batch it belongs to has been handled.
func NewBatchMessageHandler(handler MessageBatchHandler, config BatchMessageHandlerConfig) MessageHandler {
	b := newBundler(handler, config)
	return func(_ context.Context, msg *pubsub.Message) error {
		bm := &bundledMessage{msg: msg, err: make(chan error, 1)}
		size := proto.Size(&pb.PubsubMessage{
			Data:        msg.Data,
			Attributes:  msg.Attributes,
			MessageId:   msg.ID,
			OrderingKey: msg.OrderingKey,
		})
		if err := b.Add(bm, size); err != nil {
			return err
		}
		return <-bm.err
	}
}

func newBundler(handler MessageBatchHandler, config BatchMessageHandlerConfig) *bundler.Bundler {
	d := DefaultMessageBatchHandlerConfig
	b := bundler.NewBundler(&bundledMessage{}, func(bundle any) {
		handleBundle(handler, bundle.([]*bundledMessage))
	})
	b.DelayThreshold = cmp.Or(config.DelayThreshold, d.DelayThreshold)
	b.BundleCountThreshold = cmp.Or(config.CountThreshold, d.CountThreshold)
	b.BundleByteThreshold = cmp.Or(config.ByteThreshold, d.ByteThreshold)
	b.HandlerLimit = cmp.Or(config.NumGoroutines, d.NumGoroutines)
	b.BufferedByteLimit = cmp.Or(config.BufferedByteLimit, d.BufferedByteLimit)
	return b
}

func handleBundle(handler MessageBatchHandler, bundle []*bundledMessage) {
	messages := make([]*pubsub.Message, len(bundle))
	for i, bm := range bundle {
		messages[i] = bm.msg
	}

	err := handler(messages)
	batchErr, isBatchErr := errors.AsType[BatchError](err)
	for _, bm := range bundle {
		if isBatchErr {
			bm.err <- batchErr[bm.msg.ID]
		} else {
			bm.err <- err
		}
	}
}
