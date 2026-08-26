package main

import (
	"net/http"
)

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	zones := len(s.store.Zones())
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"zones":  zones,
		"events": s.bus.Seq(),
	})
}
