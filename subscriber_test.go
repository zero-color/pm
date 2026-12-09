package pm

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"cloud.google.com/go/pubsub/v2"
)

func nopHandler(context.Context, *pubsub.Message) error { return nil }

func TestSubscriber_HandleSubscriptionFunc(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)
	_, sub := newTopic(t, client, "topic")

	s := NewSubscriber()
	if err := s.HandleSubscriptionFunc(sub, nopHandler); err != nil {
		t.Fatalf("HandleSubscriptionFunc() error = %v", err)
	}
	if err := s.HandleSubscriptionFunc(sub, nopHandler); err == nil {
		t.Error("HandleSubscriptionFunc() for an already registered subscription is expected to return error")
	}
}

func TestSubscriber_HandleSubscriptionFuncMap(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)
	_, sub1 := newTopic(t, client, "topic1")
	_, sub2 := newTopic(t, client, "topic2")

	s := NewSubscriber()
	funcMap := map[*pubsub.Subscriber]MessageHandler{sub1: nopHandler, sub2: nopHandler}
	if err := s.HandleSubscriptionFuncMap(funcMap); err != nil {
		t.Fatalf("HandleSubscriptionFuncMap() error = %v", err)
	}
	if err := s.HandleSubscriptionFuncMap(funcMap); err == nil {
		t.Error("HandleSubscriptionFuncMap() for already registered subscriptions is expected to return error")
	}
	if got := len(s.handlers); got != 2 {
		t.Errorf("registered handlers = %d, want 2", got)
	}
}

func TestSubscriber_Run(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)
	topic, sub := newTopic(t, client, "topic")

	var (
		mu    sync.Mutex
		calls []string
	)
	interceptor := func(name string) SubscriptionInterceptor {
		return func(info *SubscriptionInfo, next MessageHandler) MessageHandler {
			if info.SubscriptionID != sub.ID() {
				t.Errorf("SubscriptionInfo.SubscriptionID = %q, want %q", info.SubscriptionID, sub.ID())
			}
			return func(ctx context.Context, m *pubsub.Message) error {
				mu.Lock()
				calls = append(calls, name)
				mu.Unlock()
				return next(ctx, m)
			}
		}
	}
	s := NewSubscriber(WithSubscriptionInterceptor(interceptor("first"), interceptor("last")))

	const publishCount = 2
	var received sync.WaitGroup
	received.Add(publishCount)
	err := s.HandleSubscriptionFunc(sub, func(ctx context.Context, m *pubsub.Message) error {
		m.Ack()
		received.Done()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	runErr := make(chan error, 1)
	go func() { runErr <- s.Run(ctx) }()

	for range publishCount {
		if _, err := topic.Publish(t.Context(), &pubsub.Message{Data: []byte("test")}).Get(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	received.Wait()

	cancel()
	select {
	case err := <-runErr:
		if err != nil {
			t.Errorf("Run() error = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run() didn't return after the context was canceled")
	}

	if want := []string{"first", "last", "first", "last"}; !slices.Equal(calls, want) {
		t.Errorf("interceptors called in order %v, want %v", calls, want)
	}
}
