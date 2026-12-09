package pm

import (
	"context"
	"slices"
	"testing"
	"time"

	"cloud.google.com/go/pubsub/v2"
)

func TestPublisher_Publish(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)
	topic, sub := newTopic(t, client, "topic")

	var calls []string
	interceptor := func(name string) PublishInterceptor {
		return func(next MessagePublisher) MessagePublisher {
			return func(ctx context.Context, publisher *pubsub.Publisher, m *pubsub.Message) *pubsub.PublishResult {
				calls = append(calls, name)
				m.Data = []byte("overwritten by " + name)
				return next(ctx, publisher, m)
			}
		}
	}
	publisher := NewPublisher(WithPublishInterceptor(interceptor("first"), interceptor("last")))

	if _, err := publisher.Publish(t.Context(), topic, &pubsub.Message{Data: []byte("test")}).Get(t.Context()); err != nil {
		t.Fatal(err)
	}
	if want := []string{"first", "last"}; !slices.Equal(calls, want) {
		t.Errorf("interceptors called in order %v, want %v", calls, want)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	var got string
	err := sub.Receive(ctx, func(_ context.Context, m *pubsub.Message) {
		m.Ack()
		got = string(m.Data)
		cancel()
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "overwritten by last"; got != want {
		t.Errorf("received data = %q, want %q", got, want)
	}
}
