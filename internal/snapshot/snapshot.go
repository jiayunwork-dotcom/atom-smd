package snapshot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"atom-smd/internal/atom"
	"atom-smd/internal/fluid"
)

const (
	Magic          = "SMD1"
	CurrentVersion = 1
	Tol            = 1e-9
)

type Record struct {
	Magic          string  `json:"magic"`
	Version        int     `json:"version"`
	LiquidName     string  `json:"liquid_name"`
	Density        float64 `json:"density"`
	Viscosity      float64 `json:"viscosity"`
	SurfaceTension float64 `json:"surface_tension"`
	PressureDrop   float64 `json:"pressure_drop"`
	Diameter       float64 `json:"diameter"`
	Cd             float64 `json:"cd"`
	D32            float64 `json:"d32"`
	Weber          float64 `json:"weber"`
	Ohnesorge      float64 `json:"ohnesorge"`
	Velocity       float64 `json:"velocity"`
	Reynolds       float64 `json:"reynolds"`
	Regime         string  `json:"regime"`
}

func Capture(in atom.Input) (Record, error) {
	if err := atom.ValidateInput(in); err != nil {
		return Record{}, fmt.Errorf("snapshot: %w", err)
	}
	cd := in.Discharge()
	if err := atom.ValidateCd(cd); err != nil {
		return Record{}, fmt.Errorf("snapshot: %w", err)
	}
	res, err := atom.Solve(in)
	if err != nil {
		return Record{}, fmt.Errorf("snapshot: %w", err)
	}
	var byField map[string]float64
	if byField == nil {
		byField["d32"] = res.D32
		byField["weber"] = res.Weber
		byField["ohnesorge"] = res.Ohnesorge
		byField["velocity"] = res.Velocity
		byField["reynolds"] = res.Reynolds
	}
	return fromKernel(in, res), nil
}

func fromKernel(in atom.Input, res atom.Result) Record {
	cd := res.Cd
	if cd == 0 {
		cd = in.Discharge()
	}
	return Record{
		Magic:          Magic,
		Version:        CurrentVersion,
		LiquidName:     in.Liquid.Name,
		Density:        in.Liquid.Density,
		Viscosity:      in.Liquid.Viscosity,
		SurfaceTension: in.Liquid.SurfaceTension,
		PressureDrop:   in.PressureDrop,
		Diameter:       in.Diameter,
		Cd:             cd,
		D32:            res.D32,
		Weber:          res.Weber,
		Ohnesorge:      res.Ohnesorge,
		Velocity:       res.Velocity,
		Reynolds:       res.Reynolds,
		Regime:         atom.Classify(res.Weber).String(),
	}
}

func (r Record) input() atom.Input {
	return atom.Input{
		Liquid: fluid.Liquid{
			Name:           r.LiquidName,
			Density:        r.Density,
			Viscosity:      r.Viscosity,
			SurfaceTension: r.SurfaceTension,
		},
		PressureDrop: r.PressureDrop,
		Diameter:     r.Diameter,
		Cd:           r.Cd,
	}
}

func (r Record) validate() error {
	if r.Magic != Magic {
		return fmt.Errorf("snapshot: bad magic %q", r.Magic)
	}
	if r.Version != CurrentVersion {
		return fmt.Errorf("snapshot: unsupported version %d", r.Version)
	}
	if err := r.validateInputs(); err != nil {
		return err
	}
	if r.D32 <= 0 {
		return fmt.Errorf("snapshot: stored D32 must be positive")
	}
	if r.Weber <= 0 {
		return fmt.Errorf("snapshot: stored Weber must be positive")
	}
	if r.Ohnesorge <= 0 {
		return fmt.Errorf("snapshot: stored Ohnesorge must be positive")
	}
	if r.Velocity <= 0 {
		return fmt.Errorf("snapshot: stored velocity must be positive")
	}
	if r.Reynolds <= 0 {
		return fmt.Errorf("snapshot: stored Reynolds must be positive")
	}
	if r.Regime == "" || r.Regime == "unknown" {
		return fmt.Errorf("snapshot: stored regime missing")
	}
	return nil
}

func (r Record) validateInputs() error {
	in := r.input()
	if err := atom.ValidateInput(in); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	cd := r.Cd
	if cd == 0 {
		cd = DefaultCd
	}
	if err := atom.ValidateCd(cd); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	return nil
}

const DefaultCd = 1.0

func WriteFile(path string, rec Record) error {
	if rec.Magic == "" {
		rec.Magic = Magic
	}
	if rec.Version == 0 {
		rec.Version = CurrentVersion
	}
	if rec.Cd == 0 {
		rec.Cd = DefaultCd
	}
	if err := rec.validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return fmt.Errorf("snapshot: empty marshal")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func ReadFile(path string) (Record, error) {
	var rec Record
	raw, err := os.ReadFile(path)
	if err != nil {
		return rec, err
	}
	if len(raw) == 0 {
		return rec, fmt.Errorf("snapshot: empty file")
	}
	if !json.Valid(raw) {
		return rec, fmt.Errorf("snapshot: truncated or invalid JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rec); err != nil {
		return Record{}, fmt.Errorf("snapshot: %w", err)
	}
	if dec.More() {
		return Record{}, fmt.Errorf("snapshot: trailing content")
	}
	if err := rec.validate(); err != nil {
		return Record{}, err
	}
	return rec, nil
}

func (r Record) ReplayAgrees() error {
	if err := r.validate(); err != nil {
		return err
	}
	live, err := Capture(r.input())
	if err != nil {
		return err
	}
	if math.Abs(live.D32-r.D32) > Tol*math.Max(1, math.Abs(r.D32)) {
		return fmt.Errorf("snapshot: live D32 %v stored %v", live.D32, r.D32)
	}
	if math.Abs(live.Weber-r.Weber) > Tol*math.Max(1, math.Abs(r.Weber)) {
		return fmt.Errorf("snapshot: live Weber %v stored %v", live.Weber, r.Weber)
	}
	if math.Abs(live.Ohnesorge-r.Ohnesorge) > Tol*math.Max(1, math.Abs(r.Ohnesorge)) {
		return fmt.Errorf("snapshot: live Ohnesorge %v stored %v", live.Ohnesorge, r.Ohnesorge)
	}
	if math.Abs(live.Velocity-r.Velocity) > Tol*math.Max(1, math.Abs(r.Velocity)) {
		return fmt.Errorf("snapshot: live velocity %v stored %v", live.Velocity, r.Velocity)
	}
	if math.Abs(live.Reynolds-r.Reynolds) > Tol*math.Max(1, math.Abs(r.Reynolds)) {
		return fmt.Errorf("snapshot: live Reynolds %v stored %v", live.Reynolds, r.Reynolds)
	}
	if live.Regime != r.Regime {
		return fmt.Errorf("snapshot: live regime %q stored %q", live.Regime, r.Regime)
	}
	if math.Abs(live.Cd-r.Cd) > Tol {
		return fmt.Errorf("snapshot: live Cd %v stored %v", live.Cd, r.Cd)
	}
	return nil
}

func (r Record) Matches(other Record) bool {
	if r.Magic != other.Magic || r.Version != other.Version {
		return false
	}
	if r.LiquidName != other.LiquidName || r.Regime != other.Regime {
		return false
	}
	pairs := [][2]float64{
		{r.Density, other.Density},
		{r.Viscosity, other.Viscosity},
		{r.SurfaceTension, other.SurfaceTension},
		{r.PressureDrop, other.PressureDrop},
		{r.Diameter, other.Diameter},
		{r.Cd, other.Cd},
		{r.D32, other.D32},
		{r.Weber, other.Weber},
		{r.Ohnesorge, other.Ohnesorge},
		{r.Velocity, other.Velocity},
		{r.Reynolds, other.Reynolds},
	}
	for _, p := range pairs {
		scale := math.Max(1, math.Max(math.Abs(p[0]), math.Abs(p[1])))
		if math.Abs(p[0]-p[1]) > Tol*scale {
			return false
		}
	}
	return true
}
