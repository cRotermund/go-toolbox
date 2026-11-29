# Rate Limiters

The rate limiters module contains several implementations of common rate limiting techniques for use in diverse applications.

# Installation

Just add the go module to your project.

```
go get github.com/crotermund/go-toolbox/ratelimiters
go mod tidy
```

# Usage Examples

Usage of the rate limiter objects is simple and they all conform to a common interface.

```go
type Limiter interface {

	// Gets the name of the limiter that was supplied during instantiation
	Name()
	
	// A commits check to determine if an action is allowed. The invocation contributes to the rate limt.
	Allow(ctx context.Context, key string, n int) (decision Decision, err error)

	// A non commit check to determin fi an action is allowed. The invocation does not contribute to the rate limit.
	Peek(ctx context.Context, key string, n int) (decision Decision, err error)
}
```

# Algorithms

Several algorithms are implemented, choose the algorithm that best supports your particular usecase and needs.

### Token-Bucket

The concept is based on a defined token budget at capacity `C` where work consumes `n` tokens.  Capacity is refilled at a defined rate of `R`. "Bursty-ness" is allowed and quantified at total availability of `C` at any given time.

#### Implementation Notes

Implemented with the cell-rate-algorithm. ([Wikipedia](https://en.wikipedia.org/wiki/Generic_cell_rate_algorithm)). 

Reference: [Wikipedia Link](https://en.wikipedia.org/wiki/Token_bucket)


### Leaky-Bucket

Conceptually similar to token-bucket, but the inverse.  A "leaking bucket" with capacity `C` starts empty, and drains at a rate of `R` .  Work consumes `n` volumetric units that are added to the bucket and reduce capacity `C`.

#### Implementation and Comparisons to Token-Bucket

The leaky-bucket algorithm and limiting is commonly implemented in one of two ways.  The implementation changes the outcome.

**Leaky-Bucket as a Meter**

*leaky-bucket as a meter* observes work of `n` and reports as to whether there is available capacity in `C` if yes, the work is accepted.   This implementation, when leveraging the `Allow` function on the `Limiter` interface, behaves identically to `Token-Bucket` rate limiting, where available bursting is defined at available capacity `C` at any moment in time.

```go
//When a leaky-bucket limiter is leveraged like so, the behavior will be identical to token-bucket.

d, e := lim.Allowed(ctx, "limit-key", 1)

if d.Allowed {
	//do thing
}
```

**Leaky-Bucket as a Queue**

*leaky-bucket as a queue* observes work of `n` and reports as to whether there is available capacity in `C`.  If yes, the work is accepted and added to the "bucket" (queue) but is not performed until it drains from the bucket at rate of `R`.  Leveraging this implementation eliminates bursting, and shapes the rate, strictly.

```
//When a leaky-bucket limiter is leveraged like so, work will be executed strictly at a rate of R.

//TODO -- I need to figure this out?  Extension of Wait or something else?
```
#### Implementation Notes
Implemented similarly to token-bucket with the cell-rate algorithm ([Wikipedia](https://en.wikipedia.org/wiki/Generic_cell_rate_algorithm)),

Reference: [Wikipedia Link](https://en.wikipedia.org/wiki/Leaky_bucket)

### Sliding-Window

### Fixed-Window
