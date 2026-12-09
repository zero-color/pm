package pm_attributes

import (
	"context"

	"cloud.google.com/go/pubsub/v2"
	"github.com/zero-color/pm"
)

// PublishInterceptor sets the given attributes on every published message.
// Attributes already set on a message are kept.
func PublishInterceptor(attrs map[string]string) pm.PublishInterceptor {
	return func(next pm.MessagePublisher) pm.MessagePublisher {
		return func(ctx context.Context, publisher *pubsub.Publisher, m *pubsub.Message) *pubsub.PublishResult {
			if m.Attributes == nil && len(attrs) > 0 {
				m.Attributes = make(map[string]string, len(attrs))
			}
			for k, v := range attrs {
				if _, ok := m.Attributes[k]; !ok {
					m.Attributes[k] = v
				}
			}
			return next(ctx, publisher, m)
		}
	}
}
