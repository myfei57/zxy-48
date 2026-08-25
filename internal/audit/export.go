package audit

import "medgas/internal/store"

func (r *Recorder) Recent(n int) []store.AuditEvent {
	return r.Store.Recent(n)
}
