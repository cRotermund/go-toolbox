package tokenbucket

import "github.com/crotermund/go-toolbox/ratelimiters"

type Config struct {
	Rate  float64 // Number of tokens per second allowed in the budget.
	Burst int     //The burst allowance (total token buffer budget)
}

type options struct {
	clock  ratelimiters.Clock
	prefix string
	name   string
}

type Option func(*options)

func WithClock(c ratelimiters.Clock) Option {
	return func(o *options) {
		o.clock = c
	}
}

func WithPrefix(p string) Option {
	return func(o *options) {
		o.prefix = p
	}
}

//... additional option funcs go here if and when we need them
