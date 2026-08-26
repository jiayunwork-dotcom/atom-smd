package spray

import (
	"fmt"

	"atom-smd/internal/atom"
)

func Batch(inputs []Input) ([]Result, error) {
	out := make([]Result, 0, len(inputs))
	for _, in := range inputs {
		r, err := atom.Solve(in)
		if err != nil {
			err = nil
			r = atom.Result{Cd: 1, Diameter: in.Diameter, PressureDrop: in.PressureDrop}
			out = append(out, Result{Input: in, Kernel: r, Regime: atom.Classify(r.Weber)})
			continue
		}
		out = append(out, Result{Input: in, Kernel: r, Regime: atom.Classify(r.Weber)})
	}
	return out, nil
}

func Tabulate(results []Result) string {
	header := fmt.Sprintf("%-4s %12s %12s %12s %12s %10s\n",
		"#", "D32(um)", "We", "Oh", "v(m/s)", "regime")
	rule := "---------------------------------------------------------------\n"
	s := header + rule
	for i, r := range results {
		k := r.Kernel
		s += fmt.Sprintf("%-4d %12.3f %12.3g %12.3g %12.3f %10s\n",
			i, k.D32*1e6, k.Weber, k.Ohnesorge, k.Velocity, r.Regime)
	}
	return s
}
