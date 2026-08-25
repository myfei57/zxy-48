package store

import "math"

type DensityStore struct {
	Files     *FileStore
	Table     map[float64]float64
	Reference float64
}

func NewDensityStore(files *FileStore, reference float64) (*DensityStore, error) {
	density := &DensityStore{
		Files:     files,
		Table:     map[float64]float64{},
		Reference: reference,
	}
	var payload map[float64]float64
	if err := files.ReadJSON("density.json", &payload); err != nil {
		return nil, err
	}
	for temp, value := range payload {
		density.Table[temp] = value
	}
	return density, nil
}

func (d *DensityStore) DensityAt(temp float64) float64 {
	if value, ok := d.Table[temp]; ok {
		return value
	}
	best := d.Reference
	bestDelta := math.MaxFloat64
	for key, value := range d.Table {
		delta := math.Abs(key - temp)
		if delta < bestDelta {
			bestDelta = delta
			best = value
		}
	}
	return best
}
