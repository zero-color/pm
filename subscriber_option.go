package pm

type subscriberOptions struct {
	subscriptionInterceptors []SubscriptionInterceptor
}

// SubscriberOption configures a Subscriber.
type SubscriberOption func(*subscriberOptions)

// WithSubscriptionInterceptor sets subscription interceptors.
// The first interceptor is the outermost one.
func WithSubscriptionInterceptor(interceptors ...SubscriptionInterceptor) SubscriberOption {
	return func(o *subscriberOptions) {
		o.subscriptionInterceptors = interceptors
	}
}
