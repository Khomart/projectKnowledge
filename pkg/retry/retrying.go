package retry

// RetryOptions allows configuring retry behavior per request.
type RetryOptions struct {
	MaxRetries int
}

type Option func(*RetryOptions)

func WithMaxRetries(n int) Option {
	return func(o *RetryOptions) { o.MaxRetries = n }
}
