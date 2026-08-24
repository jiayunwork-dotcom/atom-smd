# atom-smd

`atom-smd` computes the Sauter mean diameter (D32) of a pressure atomizer from
a liquid, an orifice diameter and a pressure drop. It evaluates the Weber and
Ohnesorge numbers and applies the Lefebvre correlation to estimate the
droplet size produced by a single circular orifice operating under a pressure
difference. The tool is a command-line utility: it reads a small JSON input and
prints the Sauter mean diameter, the Weber number, the Ohnesorge number and
the exit velocity.

The model is intentionally narrow. It is a droplet-size kernel for pressure
atomizers; it does not model sprayer shops, terminal settling velocities or
cyclone cut sizes. Those are separate domains.

## The correlation

The exit velocity comes from Bernoulli's relation:

    v = sqrt(2 * deltaP / rho)

Two dimensionless numbers describe the break-up:

    Weber     We = rho * v^2 * d / sigma
    Ohnesorge Oh = mu / sqrt(rho * sigma * d)

The Sauter mean diameter follows the Lefebvre form:

    D32 / d = A * We^{-0.4} * (1 + B*Oh)^n

The coefficients are pinned to:

    A = 0.48
    B = 0.80
    n = 1.00
    exponent on We = -0.4

Because of the `-0.4` power on the Weber number, a larger pressure drop (which
raises both velocity and Weber) yields a finer spray, while a larger surface
tension (which lowers the Weber number) yields a coarser spray. The orifice
diameter appears both explicitly and through the Weber and Ohnesorge numbers,
and the calibrated exponents make D32 grow as the diameter grows.

## Usage

Build and run:

    go build ./...
    go run . d32 example/water-orifice.json

Example input (water through a 0.5 mm orifice at a 2 bar pressure drop):

```json
{
  "liquid": { "name": "water" },
  "diameter": 0.5,
  "pressure_drop": 2.0,
  "unit": "mm-bar"
}
```

The `unit` field selects the convention: `mm-bar` means diameter in
millimetres and pressure drop in bar; `um-mpa` means diameter in micrometres
and pressure drop in MPa; an empty or `SI` value means metres and pascals. The
liquid may be given by `name` (resolved against a small built-in catalog of
water, ethanol, gasoline, diesel and a heavy oil) or by explicit `rho`, `mu`
and `sigma` properties in SI.

Other subcommands:

    atom-smd verify example/water-orifice.json   # check the directional invariants
    atom-smd table  example/water-orifice.json   # D32 vs pressure-drop multipliers

## Output

For the shipped water example the tool prints, in SI and in micrometres:

    D32 (Sauter) : 1.01e-05 m  (10.15 um)
    Weber number : 2747
    Ohnesorge number : 0.005257
    velocity     : 20.02 m/s

The droplet size lands in the single-digit-to-hundreds-of-micrometre range for
typical pressure atomizers and liquid properties, not in the centimetre range.

## Validation

The four primitives must be strictly positive. A non-positive pressure drop,
orifice diameter, density, viscosity or surface tension returns an error
message on stderr and a non-zero exit code, so invalid inputs fail visibly
rather than producing a meaningless number.

## Building and testing

    go test ./...

The test suite checks the velocity square-root relation, the Weber scaling
with surface tension, the directional invariants (pressure drop times four
doubles the velocity and shrinks D32; surface tension doubled halves the Weber
number and coarsens D32; diameter doubled enlarges D32) and the invalid-input
contracts.

## Project layout

    main.go              command-line entry (d32 / verify / table)
    internal/fluid       liquid properties, units, catalog, validation
    internal/atom        velocity, Weber, Ohnesorge, D32, invariants
    internal/spray       JSON input, report, verification, export
    example/             offline sample inputs

## License

MIT.
