package verifycase

import (
	"math"
	"testing"

	"medgas/internal/store"
	"medgas/internal/tank"
)

func TestMgTankTempCompensation(t *testing.T) {
	files, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	density, err := store.NewDensityStore(files, 1.0)
	if err != nil {
		t.Fatal(err)
	}
	density.Table[-20] = 1.14
	convert := tank.NewConvert(density)
	mass := convert.ToMass(100, -20)
	if math.Abs(mass-114) > 1e-9 {
		t.Fatalf("mass = %v, want 114 with temperature compensation", mass)
	}
}
