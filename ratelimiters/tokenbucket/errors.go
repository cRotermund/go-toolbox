package tokenbucket

import "errors"

var (
	//Coniguration and Instantiation Validation Errors
	ErrNilStore           = errors.New("ratelimiters.tokenbucket: nil store.  A store is required.")
	ErrInvalidConfigRate  = errors.New("ratelimiters.tokenbucket: Invalid rate configuration.  Must a float64 value greater than zero.")
	ErrInvalidConfigBurst = errors.New("ratelimiters.tokenbucket: Invalid burst configuration.  Must be an integer value greater than or equal to zero.")
)
