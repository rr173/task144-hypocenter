package domain

import "errors"

// Sentinel errors. Mapped to HTTP status in httpapi.
var (
	ErrNotFound              = errors.New("not found")
	ErrConflict              = errors.New("state conflict")
	ErrInvalid               = errors.New("invalid input")
	ErrInsufficientStations  = errors.New("insufficient stations for a definitive location")
	ErrHighAzimuthalGap      = errors.New("azimuthal gap too large; location downgraded")
	ErrCausalityViolation    = errors.New("origin time must not be later than any arrival time")
	ErrMagnitudeConflict     = errors.New("magnitude type conflict")
	ErrInsufficientPolarity  = errors.New("insufficient clear P first-motion polarities")
	ErrReconcileMismatch     = errors.New("reconcile mismatch detected")
	ErrSequenceClosed        = errors.New("aftershock sequence closed")
	ErrAlreadyFinalized      = errors.New("event already finalized")
	ErrNotReviewed           = errors.New("event not reviewed")
)
