package pm

import (
	"context"
	"slices"

	"cloud.google.com/go/pubsub/v2"
)

// MessagePublisher publishes a message. PublishInterceptor wraps it to intercept publishing.
type MessagePublisher = func(ctx context.Context, publisher *pubsub.Publisher, m *pubsub.Message) *pubsub.PublishResult

// PublishInterceptor provides a hook to intercept the execution of a publishment.
type PublishInterceptor = func(next MessagePublisher) MessagePublisher

// Publisher publishes messages through the configured interceptors.
type Publisher struct {
	publish MessagePublisher
}

// NewPublisher initializes new Publisher.
func NewPublisher(opts ...PublisherOption) *Publisher {
	var o publisherOptions
	for _, opt := range opts {
		opt(&o)
	}
	publish := MessagePublisher(publish)
	for _, interceptor := range slices.Backward(o.publishInterceptors) {
		publish = interceptor(publish)
	}
	return &Publisher{publish: publish}
}

// Publish publishes the message with the given publisher, applying the interceptors.
func (p *Publisher) Publish(ctx context.Context, publisher *pubsub.Publisher, m *pubsub.Message) *pubsub.PublishResult {
	return p.publish(ctx, publisher, m)
}

func publish(ctx context.Context, publisher *pubsub.Publisher, m *pubsub.Message) *pubsub.PublishResult {
	return publisher.Publish(ctx, m)
}
