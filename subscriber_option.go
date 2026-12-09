package pm

type subscriberOptions struct {
	subscriptionInterceptors []SubscriptionInterceptor
}

// SubscriberOption is a option to change subscriber configuration.
type SubscriberOption interface {
	apply(*subscriberOptions)
}

// WithSubscriptionInterceptor sets subscriber interceptors.
func WithSubscriptionInterceptor(interceptors ...SubscriptionInterceptor) SubscriberOption {
	return optionFunc[subscriberOptions](func(so *subscriberOptions) {
		so.subscriptionInterceptors = interceptors
	})
}
