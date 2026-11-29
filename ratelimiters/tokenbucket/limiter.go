package tokenbucket

import (
	"context"

	"github.com/crotermund/go-toolbox/ratelimiters"
	"github.com/crotermund/go-toolbox/ratelimiters/internal/timerwaits"
	"github.com/crotermund/go-toolbox/ratelimiters/internal/uuids"
)

type Limiter struct {
	name   string
	store  Store
	cfg    Config
	clock  ratelimiters.Clock
	prefix string
}

func New(
	store Store,
	cfg Config,
	opts ...Option,
) (limiter *Limiter, err error) {

	if store == nil {
		return nil, ErrNilStore
	}

	if cfg.Rate <= 0 {
		return nil, ErrInvalidConfigRate
	}

	if cfg.Burst <= 0 {
		return nil, ErrInvalidConfigBurst
	}

	o := options{
		clock: ratelimiters.RealClock{},
	}

	for _, optF := range opts {
		optF(&o)
	}

	// Generate a UUID for the name, if not specified.
	if o.name == "" {
		name, err := uuids.New()

		if err != nil {
			return nil, err
		}

		o.name = name
	}

	return &Limiter{
		store:  store,
		cfg:    cfg,
		clock:  o.clock,
		prefix: o.prefix,
	}, nil
}

func (l *Limiter) Name() string {
	return l.name
}

// TODO: implement
func (l *Limiter) Allowed(
	ctx context.Context,
	key string,
	n int,
) (decision ratelimiters.Decision, err error) {
	defaultD := ratelimiters.Decision{
		Allowed:   false,
		Remaining: -1,
	}

	return defaultD, ratelimiters.ErrNotImplemented
}

// TODO: implement
func (l *Limiter) Peek(
	ctx context.Context,
	key string,
	n int,
) (decision ratelimiters.Decision, err error) {
	defaultD := ratelimiters.Decision{
		Allowed:   false,
		Remaining: -1,
	}

	return defaultD, ratelimiters.ErrNotImplemented
}

func (l *Limiter) Wait(
	ctx context.Context,
	key string,
	n int,
) (err error) {
	for {
		decision, err := l.Allowed(ctx, key, n)

		if err != nil {
			return err
		}

		if decision.Allowed {
			return nil
		}

		err = timerwaits.Wait(ctx, decision.RetryAfter)

		if err != nil {
			return err
		}
	}
}

// Interface checks
var _ ratelimiters.Limiter = &Limiter{}
var _ ratelimiters.Waiter = &Limiter{}
