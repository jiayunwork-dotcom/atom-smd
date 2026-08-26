# atom-smd

`atom-smd` evaluates the Sauter mean diameter (D32) of a pressure atomizer
from a liquid, an orifice diameter and a pressure drop. It is delivered as a
headless HTTP service and a small CLI; it serves no web frontend.

The kernel applies Bernoulli (or Cd-corrected) orifice exit velocity, forms
the Weber and Ohnesorge numbers, and uses the Lefebvre correlation for D32.
A solved case can be written as a versioned JSON snapshot and read back.
The model is a droplet-size kernel for a single circular orifice; it does
not schedule sprayer shops or compute settling velocities.

## The correlation

Exit velocity from the pressure drop, optionally scaled by a discharge
coefficient Cd in (0, 1]:

    v = Cd * sqrt(2 * deltaP / rho)

Two dimensionless numbers describe the break-up:

    Weber     We = rho * v^2 * d / sigma
    Ohnesorge Oh = mu / sqrt(rho * sigma * d)
    Reynolds  Re = rho * v * d / mu = sqrt(We) / Oh

The Sauter mean diameter follows the Lefebvre form:

    D32 / d = A * We^{-0.4} * (1 + B*Oh)^n

The coefficients are pinned to:

    A = 0.48
    B = 0.80
    n = 1.00
    exponent on We = -0.4

A larger pressure drop (higher velocity and Weber) yields a finer spray.
A larger surface tension (lower Weber) yields a coarser spray. Cd < 1
lowers velocity, lowers Weber as Cd^2, and coarsens D32 as Cd^{-0.8};
Ohnesorge does not depend on Cd. Omitted Cd is treated as 1 (ideal
Bernoulli).

## HTTP API

With no arguments, or with the `serve` subcommand, the process listens on
`:8080`:

```
go run .
go run . serve
```

`GET /api/health` returns `{"status":"ok"}`.

`POST /api/d32` evaluates an orifice case:

```
{
  "liquid": {"name": "water"},
  "diameter": 0.5,
  "pressure_drop": 2.0,
  "unit": "mm-bar"
}
```

`POST /api/verify` runs the directional invariants on the same payload
(pressure drop times four doubles velocity and shrinks D32; surface
tension doubled halves Weber and coarsens D32).

Illegal domain input (non-positive pressure drop, orifice diameter,
density, viscosity, surface tension, or a Cd outside (0, 1]) returns
HTTP 422. Malformed JSON returns HTTP 400.

The `unit` field selects the convention: `mm-bar` means diameter in
millimetres and pressure drop in bar; `um-mpa` means diameter in
micrometres and pressure drop in MPa; an empty or `SI` value means
metres and pascals. The liquid may be given by `name` (water, ethanol,
gasoline, diesel, oil-heavy) or by explicit `rho`, `mu` and `sigma` in SI.
An optional `cd` field is the discharge coefficient.

## CLI usage

```
go build -o atom-smd .
./atom-smd                                 # HTTP on :8080
./atom-smd serve                           # same
./atom-smd d32 example/water-orifice.json  # print D32, We, Oh, velocity
./atom-smd verify example/water-orifice.json
./atom-smd table example/water-orifice.json
```

For the shipped water example the kernel reports a D32 in the
single-digit-to-tens-of-micrometre range, Weber of a few thousand, and
an exit velocity around 20 m/s.

## Building and testing

```
go test ./...
```

## Project layout

    main.go              CLI plus default HTTP listen
    internal/atom        velocity, We, Oh, Re, D32, Cd, invariants
    internal/fluid       liquid properties, units, catalog
    internal/spray       JSON input, report, verification
    internal/api         HTTP /api/health, /api/d32, /api/verify
    internal/snapshot    versioned JSON case round-trip
    example/             offline sample inputs

## License

MIT.
