package store

import "time"

type AuditEvent struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	TargetID string    `json:"target_id"`
	Message  string    `json:"message"`
	At       time.Time `json:"at"`
}

type AuditStore struct {
	Files  *FileStore
	events []AuditEvent
	limit  int
}

func NewAuditStore(files *FileStore, limit int) (*AuditStore, error) {
	auditStore := &AuditStore{
		Files:  files,
		events: []AuditEvent{},
		limit:  limit,
	}
	var payload []AuditEvent
	if err := files.ReadJSON("audit.json", &payload); err != nil {
		return nil, err
	}
	auditStore.events = payload
	return auditStore, nil
}

func (a *AuditStore) Append(event AuditEvent) error {
	a.events = append(a.events, event)
	if a.limit > 0 && len(a.events) > a.limit {
		a.events = a.events[len(a.events)-a.limit:]
	}
	return a.Files.WriteJSON("audit.json", a.events)
}

func (a *AuditStore) Recent(n int) []AuditEvent {
	if n <= 0 || n >= len(a.events) {
		return a.events
	}
	return a.events[len(a.events)-n:]
}

func (a *AuditStore) All() []AuditEvent {
	return a.events
}
