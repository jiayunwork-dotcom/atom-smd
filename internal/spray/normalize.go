package spray

import (
	"fmt"

	"atom-smd/internal/fluid"
)

type Normalized struct {
	In Input
}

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

func MustNormalize(in Input) Normalized {
	n, err := Normalize(in)
	if err != nil {
		panic(fmt.Sprintf("MustNormalize: %v", err))
	}
	return n
}
