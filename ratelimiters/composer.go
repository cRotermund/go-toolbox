package ratelimiters

import (
	"context"
	"errors"

	"github.com/crotermund/go-toolbox/ratelimiters"
)

type AllOf struct {
	limiters []ratelimiters.Limiter
}

func NewAllOf(limiters []ratelimiters.Limiter) (a *AllOf, err error) {
	if len(limiters) == 0 {
		return nil, errors.New("limiters collection can not be empty")
	}

	return &AllOf{
		limiters: limiters,
	}, nil
}

func (a *AllOf) Allowed(ctx context.Context, key string, n int) (decision Decision, err error) {

	peek, err := a.Peek(ctx, key, n)
	defD := &ratelimiters.Decision{
		Allowed:    false,
		Remaining:  -1,
		RetryAfter: nil,
	}

	if err != nil {
		return defD, err
	}

	// Don't move forward to make the commit calls, if we know there is no bandwidth
	if !peek.Allowed {
		return peek, nil
	}

	// Break out on the first failure, for the commit calls to reduce the impact of a denial, and stay efficient.
	for _, r := range a.limiters {
		d, err := r.Allowed(ctx, key, n)

		if err != nil {
			return defD, err
		}

		if !d.Allowed {
			return d, nil
		}
	}

	return &ratelimiters.Decision{
		Allowed:             true,
		Remaining:           -1, //doesn't make sense in an aggregate context
		decision.RetryAfter: nil,
	}, nil
}

// Will perform a peek across all of the ratelimiters provided during instantiation.
// If any limiter returns a false Allowed, this func will return false.  RetryAfter will be the
// largest response of all ratelimiters.
func (a *AllOf) Peek(ctx context.Context, key string, n int) (decision Decision, err error) {
	decisions := []ratelimiters.Decision{}

	for _, r := range a.limiters {
		d, err := r.Peek(ctx, r, n)

		if err != nil {
			return err
		}

		decisions.append(d)
	}

	final := &ratelimiters.Decision{
		Allowed:   true,
		Remaining: -1,
	}

	for _, d := range decisions {
		if d.Allowed {
			continue
		}

		final.Allwed = false

		if final.RetryAfter == nil || d.RetryAfter > final.RetryAfter {
			final.RetryAfter = d.RetryAfter
		}
	}

	return final, nil
}
