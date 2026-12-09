package pm

import (
	"errors"
	"sync"
	"testing"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/api/support/bundler"
)

func TestBatchError_Error(t *testing.T) {
	tests := []struct {
		name string
		b    BatchError
		want string
	}{
		{
			name: "returns error string sorted by message id",
			b: map[string]error{
				"2": errors.New("error 2"),
				"1": errors.New("error 1"),
			},
			want: "error 1 for message '1', error 2 for message '2'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.b.Error(); got != tt.want {
				t.Errorf("Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_MessageBatchHandler(t *testing.T) {
	t.Parallel()

	t.Run("messages will be processed in batch when reached the count threshold", func(t *testing.T) {
		t.Parallel()

		batchConfig := BatchMessageHandlerConfig{
			DelayThreshold:    100 * time.Millisecond,
			CountThreshold:    2,
			ByteThreshold:     1e5,
			NumGoroutines:     1,
			BufferedByteLimit: 1e5,
		}
		msgHandler := NewBatchMessageHandler(func(messages []*pubsub.Message) error {
			if len(messages) != 2 {
				t.Errorf("got message count = %v, want %v", len(messages), 2)
			}
			return nil
		}, batchConfig)

		var wg sync.WaitGroup
		wg.Go(func() {
			if err := msgHandler(t.Context(), &pubsub.Message{}); err != nil {
				t.Errorf("Error() = %v, want %v", err, nil)
			}
		})
		wg.Go(func() {
			if err := msgHandler(t.Context(), &pubsub.Message{}); err != nil {
				t.Errorf("Error() = %v, want %v", err, nil)
			}
		})
		wg.Wait()
	})

	t.Run("all message handlers receive error", func(t *testing.T) {
		t.Parallel()

		batchConfig := BatchMessageHandlerConfig{
			DelayThreshold:    100 * time.Millisecond,
			CountThreshold:    2,
			ByteThreshold:     DefaultMessageBatchHandlerConfig.ByteThreshold,
			NumGoroutines:     1,
			BufferedByteLimit: DefaultMessageBatchHandlerConfig.BufferedByteLimit,
		}
		expectedError := errors.New("error")
		msgHandler := NewBatchMessageHandler(func(messages []*pubsub.Message) error {
			return errors.New("error")
		}, batchConfig)

		var wg sync.WaitGroup
		wg.Go(func() {
			if err := msgHandler(t.Context(), &pubsub.Message{}); err == nil {
				t.Errorf("Error() = %v, want %v", err, expectedError)
			}
		})
		wg.Go(func() {
			if err := msgHandler(t.Context(), &pubsub.Message{}); err == nil {
				t.Errorf("Error() = %v, want %v", err, expectedError)
			}
		})
		wg.Wait()
	})

	t.Run("specific message handlers receive error", func(t *testing.T) {
		t.Parallel()

		batchConfig := BatchMessageHandlerConfig{
			DelayThreshold:    100 * time.Millisecond,
			CountThreshold:    2,
			ByteThreshold:     DefaultMessageBatchHandlerConfig.ByteThreshold,
			NumGoroutines:     1,
			BufferedByteLimit: DefaultMessageBatchHandlerConfig.BufferedByteLimit,
		}
		wantErr := errors.New("error")
		msgHandler := NewBatchMessageHandler(func(messages []*pubsub.Message) error {
			return BatchError{"1": wantErr}
		}, batchConfig)

		var wg sync.WaitGroup
		wg.Go(func() {
			if err := msgHandler(t.Context(), &pubsub.Message{ID: "1"}); err != wantErr {
				t.Errorf("Error() = %v, want %v", err, wantErr)
			}
		})
		wg.Go(func() {
			if err := msgHandler(t.Context(), &pubsub.Message{ID: "2"}); err != nil {
				t.Errorf("Error() = %v, want %v", err, nil)
			}
		})
		wg.Wait()
	})
}

func Test_newBundler(t *testing.T) {
	t.Parallel()

	testHanlder := func(messages []*pubsub.Message) error {
		return nil
	}

	type args struct {
		handler MessageBatchHandler
		config  BatchMessageHandlerConfig
	}
	tests := []struct {
		name        string
		args        args
		wantBundler *bundler.Bundler
	}{
		{
			name: "initialize bundler with default config",
			args: args{handler: testHanlder, config: BatchMessageHandlerConfig{}},
			wantBundler: &bundler.Bundler{
				DelayThreshold:       DefaultMessageBatchHandlerConfig.DelayThreshold,
				BundleCountThreshold: DefaultMessageBatchHandlerConfig.CountThreshold,
				BundleByteThreshold:  DefaultMessageBatchHandlerConfig.ByteThreshold,
				BundleByteLimit:      0,
				BufferedByteLimit:    DefaultMessageBatchHandlerConfig.BufferedByteLimit,
				HandlerLimit:         10,
			},
		},
		{
			name: "initialize bundler with custom config",
			args: args{
				handler: testHanlder,
				config: BatchMessageHandlerConfig{
					DelayThreshold:    100 * time.Millisecond,
					CountThreshold:    10,
					ByteThreshold:     1e4,
					NumGoroutines:     5,
					BufferedByteLimit: 1e8,
				},
			},
			wantBundler: &bundler.Bundler{
				DelayThreshold:       100 * time.Millisecond,
				BundleCountThreshold: 10,
				BundleByteThreshold:  1e4,
				BundleByteLimit:      0,
				BufferedByteLimit:    1e8,
				HandlerLimit:         5,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newBundler(tt.args.handler, tt.args.config)
			if diff := cmp.Diff(got, tt.wantBundler, cmpopts.IgnoreUnexported(bundler.Bundler{})); diff != "" {
				t.Errorf("newBundler() = (-got +want):\n%s", diff)
			}
		})
	}
}
