package ratelimiters

import (
	"context"

	"github.com/crotermund/go-toolbox/ratelimiters/internal/timerwaits"
)

// TODO: THIS IS DRAFT - DEPRECATED
// The revised implementation plan in my mind involves "Wait" being an interface
// the various limiter implementations define, given that there may be algorithm-specific
// nuance that shapes behavior (see: token vs. leaky bucket...)
func Wait(ctx context.Context, lim Limiter, key string, n int) error {
	for {
		decision, err := lim.Allow(ctx, key, n)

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
