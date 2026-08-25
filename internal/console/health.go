package console

import (
	"net/http"
	"time"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
		"tanks":  len(s.Deps.Stores.Tanks.All()),
		"wards":  len(s.Deps.Wards.All()),
	})
}
