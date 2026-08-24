// Command atom-smd computes the Sauter mean diameter (D32) of a pressure
// atomizer from a liquid, an orifice diameter and a pressure drop. It applies
// the Lefebvre correlation and reports the droplet size together with the
// Weber number, the Ohnesorge number and the exit velocity.
//
// Usage:
//
//	atom-smd d32 example/water-orifice.json
//
// The "d32" subcommand reads a JSON input file and prints D32, We, Oh and the
// velocity. Invalid inputs (non-positive pressure drop, diameter, density,
// viscosity or surface tension) print a message to stderr and exit non-zero.
package main

import (
	"fmt"
	"os"

	"atom-smd/internal/atom"
	"atom-smd/internal/spray"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: atom-smd <command> [args]")
		fmt.Fprintln(os.Stderr, "commands:")
		fmt.Fprintln(os.Stderr, "  d32 <input.json>   print D32, We, Oh and velocity")
		return 2
	}
	switch args[0] {
	case "d32":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: atom-smd d32 <input.json>")
			return 2
		}
		return cmdD32(args[1])
	case "help", "-h", "--help":
		fmt.Fprintln(os.Stderr, "atom-smd: pressure atomization Sauter mean diameter")
		fmt.Fprintln(os.Stderr, "  d32 <input.json>   print D32, We, Oh and velocity")
		return 0
	case "verify":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: atom-smd verify <input.json>")
			return 2
		}
		return cmdVerify(args[1])
	case "table":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: atom-smd table <input.json> [factor...]")
			return 2
		}
		return cmdTable(args[1], args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		return 2
	}
}

func cmdD32(path string) int {
	in, err := spray.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	res, err := atom.Solve(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	r := spray.Result{Input: in, Kernel: res, Regime: atom.Classify(res.Weber)}
	fmt.Print(spray.Report(r))
	return 0
}

func cmdVerify(path string) int {
	in, err := spray.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	rep, err := spray.NewVerify(in).Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Print(rep.String())
	if !rep.OK {
		return 1
	}
	return 0
}

func cmdTable(path string, factors []string) int {
	in, err := spray.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fs := []float64{0.25, 0.5, 1, 2, 4}
	if len(factors) > 0 {
		fs = fs[:0]
		for _, s := range factors {
			var v float64
			if _, err := fmt.Sscanf(s, "%g", &v); err != nil {
				fmt.Fprintf(os.Stderr, "bad factor %q: %v\n", s, err)
				return 2
			}
			fs = append(fs, v)
		}
	}
	fam := atom.Family{Base: in, Key: atom.AxisPressureDrop, Factor: fs}
	series, err := fam.Series()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Println("pressure-drop multiplier -> D32 (um)")
	for i, f := range fs {
		fmt.Printf("  x%-6.3g -> %.3f um\n", f, series[i]*1e6)
	}
	return 0
}
