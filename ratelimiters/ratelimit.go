package ratelimiters

import (
	"context"
	"time"
)

type Decision struct {
	Allowed    bool
	Remaining  int64         // -1 if unknown
	RetryAfter time.Duration // 0 if allowed
}

type Limiter interface {
	// Gets the name of the limiter that was supplied during instantiation
	Name()

	// A commit-check to determine if an action is allowed.  The invocation contributes to the rate limt.
	Allow(ctx context.Context, key string, n int) (decision Decision, err error)

	// A non-commit-check to determin fi an action is allowed.  The invocation does not contribute to the rate limit.
	Peek(ctx context.Context, key string, n int) (decision Decision, err error)
}

type Waiter interface {
	Limiter

	// Typically a blocking-wait that will return when space in the budget is available for the operation.
	Wait(ctx context.Context, key string, n int) error
}
