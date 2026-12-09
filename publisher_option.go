package pm

type publisherOptions struct {
	publishInterceptors []PublishInterceptor
}

// PublisherOption is a option to change publisher configuration.
type PublisherOption interface {
	apply(*publisherOptions)
}

// WithPublishInterceptor sets publish interceptors.
func WithPublishInterceptor(interceptors ...PublishInterceptor) PublisherOption {
	return optionFunc[publisherOptions](func(po *publisherOptions) {
		po.publishInterceptors = interceptors
	})
}
