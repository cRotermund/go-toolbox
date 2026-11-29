package leakybucket

import "github.com/crotermund/go-toolbox/ratelimiters"

type Limiter struct {
	store  Store
	cfg    Config
	clock  ratelimiters.Clock
	prefix string
}
