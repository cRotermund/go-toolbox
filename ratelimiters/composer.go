package ratelimiters

import (
	"context"
	"errors"
	"time"
)

type AllOf struct {
	limiters []Limiter
}

func NewAllOf(limiters []Limiter) (a *AllOf, err error) {
	if len(limiters) == 0 {
		return nil, errors.New("limiters collection can not be empty")
	}

	return &AllOf{
		limiters: limiters,
	}, nil
}

func (a *AllOf) Allowed(ctx context.Context, key string, n int) (decision Decision, err error) {
	defaultD := Decision{
		Allowed:   false,
		Remaining: -1,
	}

	peek, err := a.Peek(ctx, key, n)

	if err != nil {
		return defaultD, err
	}

	// Don't move forward to make the commit calls, if we know there is no bandwidth
	if !peek.Allowed {
		return peek, nil
	}

	// Break out on the first failure, for the commit calls to reduce the impact of a denial, and stay efficient.
	for _, r := range a.limiters {
		d, err := r.Allowed(ctx, key, n)

		if err != nil {
			return defaultD, err
		}

		if !d.Allowed {
			return d, nil
		}
	}

	return Decision{
		Allowed:    true,
		Remaining:  -1, //doesn't make sense in an aggregate context
		RetryAfter: time.Duration(0),
	}, nil
}

// Will perform a peek across all of the ratelimiters provided during instantiation.
// If any limiter returns a false Allowed, this func will return false.  RetryAfter will be the
// largest response of all ratelimiters.
func (a *AllOf) Peek(ctx context.Context, key string, n int) (decision Decision, err error) {
	defaultD := Decision{
		Allowed:    false,
		Remaining:  -1,
		RetryAfter: time.Duration(0),
	}

	decisions := []Decision{}

	for _, r := range a.limiters {
		d, err := r.Peek(ctx, key, n)

		if err != nil {
			return defaultD, err
		}

		decisions = append(decisions, d)
	}

	final := Decision{
		Allowed:    true,
		Remaining:  -1,
		RetryAfter: time.Duration(0),
	}

	for _, d := range decisions {
		if d.Allowed {
			continue
		}

		final.Allowed = false

		if final.RetryAfter == time.Duration(0) || d.RetryAfter > final.RetryAfter {
			final.RetryAfter = d.RetryAfter
		}
	}

	return final, nil
}
