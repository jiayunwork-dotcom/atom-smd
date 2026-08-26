package snapshot

import (
	"os"
	"path/filepath"
	"testing"

	"atom-smd/internal/atom"
	"atom-smd/internal/fluid"
)

func sampleInput() atom.Input {
	return atom.Input{
		Liquid:       fluid.ReferenceWater(),
		PressureDrop: fluid.BarToPa(2),
		Diameter:     fluid.MMToM(0.5),
	}
}

func TestSnapshotRoundTripAgrees(t *testing.T) {
	rec, err := Capture(sampleInput())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "orifice.snap.json")
	if err := WriteFile(path, rec); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Matches(rec) {
		t.Fatalf("round-trip mismatch: %+v vs %+v", got, rec)
	}
	if err := got.ReplayAgrees(); err != nil {
		t.Fatal(err)
	}
	if got.D32 <= 0 || got.D32 > 1e-3 {
		t.Fatalf("stored D32 %v out of micron-to-sub-mm range", got.D32)
	}
	if got.Cd != 1 {
		t.Fatalf("Bernoulli case must store Cd=1, got %v", got.Cd)
	}
}

func TestSnapshotTruncationKeepsPriorFile(t *testing.T) {
	rec, err := Capture(sampleInput())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	if err := WriteFile(good, rec); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(dir, "trunc.json")
	raw, err := os.ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 40 {
		t.Fatal("snapshot too small to truncate")
	}
	if err := os.WriteFile(bad, raw[:len(raw)/2], 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(bad); err == nil {
		t.Fatal("truncated JSON must be rejected")
	}
	kept, err := ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	if err := kept.ReplayAgrees(); err != nil {
		t.Fatal(err)
	}
	if !kept.Matches(rec) {
		t.Fatal("prior snapshot must still match the live kernel")
	}
}

func TestEmptyFileRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil {
		t.Fatal("empty file must be rejected")
	}
}

func TestCaptureRejectsIllegalPressure(t *testing.T) {
	in := sampleInput()
	in.PressureDrop = 0
	if _, err := Capture(in); err == nil {
		t.Fatal("zero pressure drop must not snapshot")
	}
}

func TestCdSnapshotReplayAgrees(t *testing.T) {
	in := sampleInput()
	in.Cd = 0.72
	rec, err := Capture(in)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "cd.snap.json")
	if err := WriteFile(path, rec); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.ReplayAgrees(); err != nil {
		t.Fatal(err)
	}
	if got.Cd != 0.72 {
		t.Fatalf("stored Cd %v, want 0.72", got.Cd)
	}
}

func TestTamperedD32FailsReplay(t *testing.T) {
	rec, err := Capture(sampleInput())
	if err != nil {
		t.Fatal(err)
	}
	rec.D32 = rec.D32 * 1.5
	if err := rec.ReplayAgrees(); err == nil {
		t.Fatal("tampered D32 must fail replay")
	}
}
