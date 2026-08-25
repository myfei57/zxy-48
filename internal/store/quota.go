package store

import "fmt"

type QuotaSnapshot struct {
	WardID     string  `json:"ward_id"`
	WeekKey    string  `json:"week_key"`
	Limit      float64 `json:"limit"`
	Used       float64 `json:"used"`
	Configured float64 `json:"configured"`
}

type QuotaStore struct {
	Files  *FileStore
	quotas map[string]QuotaSnapshot
}

func NewQuotaStore(files *FileStore) (*QuotaStore, error) {
	quotaStore := &QuotaStore{
		Files:  files,
		quotas: map[string]QuotaSnapshot{},
	}
	var payload map[string]QuotaSnapshot
	if err := files.ReadJSON("quotas.json", &payload); err != nil {
		return nil, err
	}
	for wardID, snapshot := range payload {
		quotaStore.quotas[wardID] = snapshot
	}
	return quotaStore, nil
}

func (q *QuotaStore) Save(snapshot QuotaSnapshot) error {
	q.quotas[snapshot.WardID] = snapshot
	return q.Files.WriteJSON("quotas.json", q.quotas)
}

func (q *QuotaStore) Load(wardID string) (QuotaSnapshot, error) {
	snapshot, ok := q.quotas[wardID]
	if !ok {
		return QuotaSnapshot{}, fmt.Errorf("quota for ward %s not found", wardID)
	}
	return snapshot, nil
}

func (q *QuotaStore) All() []QuotaSnapshot {
	out := make([]QuotaSnapshot, 0, len(q.quotas))
	for _, snapshot := range q.quotas {
		out = append(out, snapshot)
	}
	return out
}
