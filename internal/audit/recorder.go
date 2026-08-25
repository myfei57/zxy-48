package audit

import (
	"time"

	"github.com/google/uuid"

	"medgas/internal/store"
)

type Recorder struct {
	Store *store.AuditStore
}

func NewRecorder(store *store.AuditStore) *Recorder {
	return &Recorder{Store: store}
}

func (r *Recorder) Record(kind string, targetID string, message string) error {
	return r.Store.Append(store.AuditEvent{
		ID:       uuid.NewString(),
		Kind:     kind,
		TargetID: targetID,
		Message:  message,
		At:       time.Now().UTC(),
	})
}
