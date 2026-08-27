package calibrate_test

import (
	"testing"

	"atom-smd/internal/calibrate"
)

func TestDefaultCatalogPasses(t *testing.T) {
	cases := calibrate.DefaultCatalog()
	if err := calibrate.ValidateCatalog(cases); err != nil {
		t.Fatal(err)
	}
	rep, err := calibrate.RunSuite(cases)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK() {
		t.Fatalf("suite failed:\n%s", rep.String())
	}
}

func TestCrossCheckInvariantsWater(t *testing.T) {
	ref := calibrate.DefaultCatalog()[0]
	if err := calibrate.CrossCheckInvariants(ref); err != nil {
		t.Fatal(err)
	}
}

func TestBatchCalibrationSummary(t *testing.T) {
	b := calibrate.BatchCalibration{Cases: calibrate.DefaultCatalog()}
	s := b.Summary()
	if s == "" {
		t.Fatal("empty summary")
	}
}
