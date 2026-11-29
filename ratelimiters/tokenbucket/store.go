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
