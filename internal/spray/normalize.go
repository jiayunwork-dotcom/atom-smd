package spray

import (
	"fmt"

	"atom-smd/internal/fluid"
)

// Normalized is an Input already expressed in SI, with every field validated.
type Normalized struct {
	In Input
}

// Normalize converts an Input, validates it and returns the SI form. It is a
// thin wrapper used by the CLI so that validation and conversion happen in one
// place. It returns a descriptive error for any non-positive primitive.
func Normalize(in Input) (Normalized, error) {
	if err := in.Liquid.Validate(); err != nil {
		return Normalized{}, err
	}
	if err := fluid.ValidatePressureDrop(in.PressureDrop); err != nil {
		return Normalized{}, err
	}
	if err := fluid.ValidateOrifice(in.Diameter); err != nil {
		return Normalized{}, err
	}
	return Normalized{In: in}, nil
}

// MustNormalize is like Normalize but panics on error. It is only for callers
// that build inputs from already-validated constants (e.g. table tests); do
// not use it on user input.
func MustNormalize(in Input) Normalized {
	n, err := Normalize(in)
	if err != nil {
		panic(fmt.Sprintf("MustNormalize: %v", err))
	}
	return n
}
