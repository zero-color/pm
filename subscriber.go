package pm

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"

	"cloud.google.com/go/pubsub/v2"
)

// MessageHandler handles a message. SubscriptionInterceptor wraps it to intercept message handling.
type MessageHandler = func(ctx context.Context, m *pubsub.Message) error

// Subscriber runs pull subscriptions, handling their messages through the configured interceptors.
type Subscriber struct {
	opts     subscriberOptions
	mu       sync.Mutex
	handlers map[string]subscriptionHandler
}

type subscriptionHandler struct {
	subscription *pubsub.Subscriber
	handle       MessageHandler
}

// NewSubscriber initializes new Subscriber.
func NewSubscriber(opts ...SubscriberOption) *Subscriber {
	s := &Subscriber{handlers: map[string]subscriptionHandler{}}
	for _, opt := range opts {
		opt(&s.opts)
	}
	return s
}

// HandleSubscriptionFunc registers the handler for the subscription.
// It returns an error if a handler for the subscription is already registered.
func (s *Subscriber) HandleSubscriptionFunc(subscription *pubsub.Subscriber, f MessageHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := subscription.ID()
	if _, ok := s.handlers[id]; ok {
		return fmt.Errorf("handler for subscription '%s' is already registered", id)
	}
	s.handlers[id] = subscriptionHandler{subscription: subscription, handle: f}
	return nil
}

// HandleSubscriptionFuncMap registers multiple subscription handlers at once.
func (s *Subscriber) HandleSubscriptionFuncMap(funcMap map[*pubsub.Subscriber]MessageHandler) error {
	var errs []error
	for sub, f := range funcMap {
		errs = append(errs, s.HandleSubscriptionFunc(sub, f))
	}
	return errors.Join(errs...)
}

// Run receives messages from all registered subscriptions until ctx is done.
// It blocks until every subscription stops and returns their errors joined.
func (s *Subscriber) Run(ctx context.Context) error {
	s.mu.Lock()
	handlers := slices.Collect(maps.Values(s.handlers))
	s.mu.Unlock()

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)
	for _, h := range handlers {
		info := &SubscriptionInfo{SubscriptionID: h.subscription.ID()}
		handle := h.handle
		for _, interceptor := range slices.Backward(s.opts.subscriptionInterceptors) {
			handle = interceptor(info, handle)
		}
		wg.Go(func() {
			err := h.subscription.Receive(ctx, func(ctx context.Context, m *pubsub.Message) {
				_ = handle(ctx, m)
			})
			if err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("subscription '%s': %w", info.SubscriptionID, err))
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
