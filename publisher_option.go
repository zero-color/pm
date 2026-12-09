package pm

type publisherOptions struct {
	publishInterceptors []PublishInterceptor
}

// PublisherOption configures a Publisher.
type PublisherOption func(*publisherOptions)

// WithPublishInterceptor sets publish interceptors.
// The first interceptor is the outermost one.
func WithPublishInterceptor(interceptors ...PublishInterceptor) PublisherOption {
	return func(o *publisherOptions) {
		o.publishInterceptors = interceptors
	}
}
