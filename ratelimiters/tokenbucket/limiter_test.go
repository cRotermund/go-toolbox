package tokenbucket

import (
	"errors"
	"testing"
)

func TestCtorValidation(t *testing.T) {
	t.Run("zero rate", func(t *testing.T) {
		s := &MemoryStore{}
		cfg := Config{
			Rate:  0,
			Burst: 1,
		}

		_, err := New(s, cfg)

		if err == nil || !errors.Is(err, ErrInvalidConfigRate) {
			t.Fatalf("Expected an invalid rate configuration error")
		}
	})
	t.Run("negative rate", func(t *testing.T) {
		s := &MemoryStore{}
		cfg := Config{
			Rate:  1,
			Burst: 0,
		}

		_, err := New(s, cfg)

		if err == nil || !errors.Is(err, ErrInvalidConfigBurst) {
			t.Fatalf("Expected an invalid burst configuration error")
		}
	})
	t.Run("nil store", func(t *testing.T) {
		cfg := Config{
			Rate:  1,
			Burst: 1,
		}

		_, err := New(nil, cfg)

		if err == nil || !errors.Is(err, ErrNilStore) {
			t.Fatalf("Expected a nil store configuration error")
		}
	})
}

func TestAllowOpenSimpleCases(t *testing.T) {
	t.Run("simple single", func(t *testing.T) {
		lim := newLimiter(t)

		d, err := lim.Allowed(t.Context(), "test-key", 1)
		if err != nil {
			tErrUnexpectedGeneric(t, err)
		}

		if !d.Allowed {
			t.Fatalf("Expected the limiter to allow the operation")
		}
	})

	t.Run("simple double", func(t *testing.T) {
		lim := newLimiter(t)

		// Op 1
		d, err := lim.Allowed(t.Context(), "test-key", 1)
		if err != nil {
			tErrUnexpectedGeneric(t, err)
		}

		if !d.Allowed {
			t.Fatalf("Expected the limiter to allow operation 1")
		}

		//Op 2
		d, err = lim.Allowed(t.Context(), "test-key", 1)
		if err != nil {
			tErrUnexpectedGeneric(t, err)
		}

		if !d.Allowed {
			t.Fatalf("Expected the limiter to allow operation 2")
		}
	})
}

func TestAllowOpenMultiInvocations(t *testing.T) {
	tests := []struct {
		name        string
		invocations int
	}{
		{name: "one", invocations: 1},
		{name: "two", invocations: 2},
		{name: "four", invocations: 4},
		{name: "eight", invocations: 8},
		{name: "sixteen", invocations: 16},
		{name: "thirty-two", invocations: 32},
		{name: "sixty-four", invocations: 64},
		{name: "one-hundred-twenty-eight", invocations: 128},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lim := newLimiter(t)

			i := 0
			for i < tc.invocations {
				d, err := lim.Allowed(t.Context(), "test-key", 1)
				if err != nil {
					tErrUnexpectedGeneric(t, err)
				}

				if !d.Allowed {
					t.Fatalf("Expected limiter to allow operation. (invocation %d)", i)
				}

				i++
			}

		})
	}
}

func TestAllowClosedSimple(t *testing.T) {
	lim := newLimiterP(t, 1, 1)

	// Op 1 - Expecte Allow
	d, err := lim.Allowed(t.Context(), "test-key", 1)
	if err != nil {
		tErrUnexpectedGeneric(t, err)
	}

	if !d.Allowed {
		t.Fatalf("Expected the limiter to allow operation 1")
	}

	//Op 2 - Expect Deny
	d, err = lim.Allowed(t.Context(), "test-key", 1)
	if err != nil {
		tErrUnexpectedGeneric(t, err)
	}

	if d.Allowed {
		t.Fatalf("Expected the limiter to deny operation 2")
	}
}

func newLimiter(t *testing.T) *Limiter {
	s := &MemoryStore{}
	cfg := Config{
		Rate:  300,
		Burst: 300,
	}

	lim, err := New(s, cfg)

	if err != nil {
		t.Fatalf("Unexpected error building limiter: %s", err)
	}

	return lim
}

func newLimiterP(t *testing.T, rate float64, burst int) *Limiter {
	s := &MemoryStore{}
	cfg := Config{
		Rate:  rate,
		Burst: burst,
	}

	lim, err := New(s, cfg)

	if err != nil {
		t.Fatalf("Unexpected error building limiter: %s", err)
	}

	return lim
}

func tErrUnexpectedGeneric(t *testing.T, err error) {
	t.Fatalf("Unexpected error invoking limiter %s", err)
}
