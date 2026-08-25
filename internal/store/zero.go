package store

type ZeroStore struct {
	Files   *FileStore
	values  map[string]float64
	windows map[string]string
}

func NewZeroStore(files *FileStore) (*ZeroStore, error) {
	zero := &ZeroStore{
		Files:   files,
		values:  map[string]float64{},
		windows: map[string]string{},
	}
	var payload struct {
		Values  map[string]float64 `json:"values"`
		Windows map[string]string  `json:"windows"`
	}
	if err := files.ReadJSON("zero.json", &payload); err != nil {
		return nil, err
	}
	for meterID, value := range payload.Values {
		zero.values[meterID] = value
	}
	for meterID, windowID := range payload.Windows {
		zero.windows[meterID] = windowID
	}
	return zero, nil
}

func (z *ZeroStore) Save(meterID string, zero float64, windowID string) error {
	z.values[meterID] = zero
	z.windows[meterID] = windowID
	return z.Files.WriteJSON("zero.json", map[string]any{
		"values":  z.values,
		"windows": z.windows,
	})
}

func (z *ZeroStore) Load(meterID string, windowID string) float64 {
	return z.values[meterID]
}

func (z *ZeroStore) WindowFor(meterID string) string {
	return z.windows[meterID]
}
