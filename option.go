package pm

// optionFunc adapts a plain function to the option interfaces of Publisher and Subscriber.
type optionFunc[T any] func(*T)

func (f optionFunc[T]) apply(o *T) { f(o) }
