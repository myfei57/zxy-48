package store

import (
	"fmt"
	"time"
)

type TankSnapshot struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Service     string    `json:"service"`
	Capacity    float64   `json:"capacity"`
	Level       float64   `json:"level"`
	Temperature float64   `json:"temperature"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TankStore struct {
	Files *FileStore
	Order *OrderLog
	tanks map[string]TankSnapshot
}

func NewTankStore(files *FileStore, order *OrderLog) (*TankStore, error) {
	tankStore := &TankStore{
		Files: files,
		Order: order,
		tanks: map[string]TankSnapshot{},
	}
	var payload map[string]TankSnapshot
	if err := files.ReadJSON("tanks.json", &payload); err != nil {
		return nil, err
	}
	for tankID, snapshot := range payload {
		tankStore.tanks[tankID] = snapshot
	}
	return tankStore, nil
}

func (t *TankStore) Save(snapshot TankSnapshot) error {
	t.tanks[snapshot.ID] = snapshot
	t.Order.Add("level")
	return t.Files.WriteJSON("tanks.json", t.tanks)
}

func (t *TankStore) Load(id string) (TankSnapshot, error) {
	snapshot, ok := t.tanks[id]
	if !ok {
		return TankSnapshot{}, fmt.Errorf("tank %s not found", id)
	}
	return snapshot, nil
}

func (t *TankStore) LoadLevel(id string) (float64, error) {
	snapshot, err := t.Load(id)
	if err != nil {
		return 0, err
	}
	return snapshot.Level, nil
}

func (t *TankStore) All() []TankSnapshot {
	out := make([]TankSnapshot, 0, len(t.tanks))
	for _, snapshot := range t.tanks {
		out = append(out, snapshot)
	}
	return out
}
