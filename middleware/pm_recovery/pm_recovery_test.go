package pm_recovery

import (
	"context"
	"testing"

	"cloud.google.com/go/pubsub/v2"
	"github.com/zero-color/pm"
)

func TestSubscriptionInterceptor(t *testing.T) {
	t.Parallel()

	next := func(ctx context.Context, m *pubsub.Message) error {
		panic("panic")
	}

	t.Run("recovers with default recovery handler", func(t *testing.T) {
		t.Parallel()
		interceptor := SubscriptionInterceptor()
		if err := interceptor(&pm.SubscriptionInfo{}, next)(t.Context(), &pubsub.Message{}); err == nil {
			t.Error("A recovered panic is expected to be returned as an error")
		}
	})

	t.Run("recovers with custom recovery handler", func(t *testing.T) {
		t.Parallel()

		var called bool
		opts := []Option{WithRecoveryHandler(func(ctx context.Context, p any) {
			called = true
		})}
		interceptor := SubscriptionInterceptor(opts...)
		_ = interceptor(&pm.SubscriptionInfo{}, next)(t.Context(), &pubsub.Message{})
		if !called {
			t.Error("The custom recovery handler is not called")
		}
	})

	t.Run("recovers with debug recovery handler", func(t *testing.T) {
		t.Parallel()

		opts := []Option{WithDebugRecoveryHandler()}
		interceptor := SubscriptionInterceptor(opts...)
		_ = interceptor(&pm.SubscriptionInfo{}, next)(t.Context(), &pubsub.Message{})
	})
}
