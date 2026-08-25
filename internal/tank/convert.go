package tank

import "medgas/internal/store"

type Convert struct {
	Density *store.DensityStore
}

func NewConvert(density *store.DensityStore) *Convert {
	return &Convert{Density: density}
}

func (c *Convert) ToMass(level float64, temperature float64) float64 {
	density := c.Density.DensityAt(temperature)
	return level * density
}
