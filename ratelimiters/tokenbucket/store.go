package tokenbucket

import (
	"context"
	"time"

	"github.com/crotermund/go-toolbox/ratelimiters"
)

type Store interface {
	Take(
		ctx context.Context,
		key string,
		n int,
		cfg Config,
		now time.Time,
	) (ratelimiters.Decision, error)
}

type MemoryStore struct{}

// TODO: implement
func (m *MemoryStore) Take(
	ctx context.Context,
	key string,
	n int,
	cfg Config,
	now time.Time,
) (ratelimiters.Decision, error) {
	defaultD := ratelimiters.Decision{
		Allowed:   false,
		Remaining: -1,
	}

	return defaultD, ratelimiters.ErrNotImplemented
}
