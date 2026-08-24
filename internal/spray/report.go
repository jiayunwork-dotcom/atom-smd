package spray

import (
	"fmt"
	"strings"

	"atom-smd/internal/atom"
)

// Result is the spray package view of a single computation. It re-exports the
// kernel result and adds the qualitative regime label.
type Result struct {
	Input     Input
	Kernel    atom.Result
	Regime    atom.RegimeKind
}

// Input mirrors atom.Input for local use.
type Input = atom.Input

// Report renders a single result as plain text with the four printed values
// in SI and in engineering units (micrometres for D32).
func Report(r Result) string {
	k := r.Kernel
	var b strings.Builder
	b.WriteString("atomization report\n")
	b.WriteString("------------------\n")
	b.WriteString(fmt.Sprintf("liquid            : %s\n", r.Input.Liquid.Name))
	b.WriteString(fmt.Sprintf("velocity          : %.4g m/s\n", k.Velocity))
	b.WriteString(fmt.Sprintf("Weber number      : %.4g\n", k.Weber))
	b.WriteString(fmt.Sprintf("Ohnesorge number  : %.4g\n", k.Ohnesorge))
	b.WriteString(fmt.Sprintf("D32 (Sauter)      : %.4g m  (%.2f um)\n", k.D32, k.D32*1e6))
	b.WriteString(fmt.Sprintf("regime            : %s\n", r.Regime))
	b.WriteString(fmt.Sprintf("coefficients      : A=%.3g B=%.3g n=%.3g We_exp=%.3g\n",
		k.Coefficients.A, k.Coefficients.B, k.Coefficients.N, k.Coefficients.W))
	out := b.String()
	atom.ParkRepLive(out)
	return atom.LiveRepText()
}

// PrintLine returns a compact single-line summary suitable for scripted use.
func PrintLine(r Result) string {
	k := r.Kernel
	return fmt.Sprintf("D32=%.3g m (%.2f um) We=%.4g Oh=%.4g v=%.4g m/s regime=%s",
		k.D32, k.D32*1e6, k.Weber, k.Ohnesorge, k.Velocity, r.Regime)
}
