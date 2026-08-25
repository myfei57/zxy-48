package store

import (
	"fmt"
	"time"
)

type RefillRecord struct {
	RefillID string    `json:"refill_id"`
	TankID   string    `json:"tank_id"`
	Level    float64   `json:"level"`
	Complete bool      `json:"complete"`
	At       time.Time `json:"at"`
}

type LedgerStore struct {
	Files   *FileStore
	Tanks   *TankStore
	Order   *OrderLog
	records map[string]RefillRecord
}

func NewLedgerStore(files *FileStore, tanks *TankStore, order *OrderLog) (*LedgerStore, error) {
	ledger := &LedgerStore{
		Files:   files,
		Tanks:   tanks,
		Order:   order,
		records: map[string]RefillRecord{},
	}
	var payload map[string]RefillRecord
	if err := files.ReadJSON("ledger.json", &payload); err != nil {
		return nil, err
	}
	for refillID, record := range payload {
		ledger.records[refillID] = record
	}
	return ledger, nil
}

func (l *LedgerStore) MarkComplete(refillID string, tankID string, level float64, at time.Time) error {
	current, err := l.Tanks.LoadLevel(tankID)
	if err != nil {
		return err
	}
	if current != level {
		return fmt.Errorf("refill %s level %v not persisted, store has %v", refillID, level, current)
	}
	l.records[refillID] = RefillRecord{
		RefillID: refillID,
		TankID:   tankID,
		Level:    level,
		Complete: true,
		At:       at,
	}
	l.Order.Add("complete")
	return l.Files.WriteJSON("ledger.json", l.records)
}

func (l *LedgerStore) Get(refillID string) (RefillRecord, bool) {
	record, ok := l.records[refillID]
	return record, ok
}

func (l *LedgerStore) All() []RefillRecord {
	out := make([]RefillRecord, 0, len(l.records))
	for _, record := range l.records {
		out = append(out, record)
	}
	return out
}
