package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"substationmonitor/internal/access"
	"substationmonitor/internal/env"
	"substationmonitor/internal/event"
)

const serviceVersion = "1.4.0"

func (s *Server) handlePage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(s.page)
}

func (s *Server) handleConsole(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.view.Summary())
}

func (s *Server) handleZones(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Zones())
}

func (s *Server) handleConsoleZone(w http.ResponseWriter, r *http.Request) {
	zone := r.URL.Query().Get("zone")
	if zone == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "zone query is required"})
		return
	}
	e, summary, ok := s.view.Zone(zone)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "zone not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"env": e, "alarm": summary})
}

func (s *Server) handleVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"service": "substationmonitor", "version": serviceVersion})
}

func (s *Server) handleEnvHistory(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Histories(20))
}

func (s *Server) handleEnvStats(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Stats())
}

func (s *Server) handleSample(w http.ResponseWriter, r *http.Request) {
	var req env.Env
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	req.UpdatedAt = time.Now()
	if err := s.mon.Sample(r.Context(), req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.bus.Publish(event.Event{Type: "env.updated", Zone: req.Zone, Payload: req.Room})
	writeJSON(w, http.StatusOK, map[string]string{"zone": req.Zone, "status": "sampled"})
}

func (s *Server) handleSmoke(w http.ResponseWriter, r *http.Request) {
	var req env.Env
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.mon.TriggerSmoke(r.Context(), req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.bus.Publish(event.Event{Type: "env.smoke", Zone: req.Zone, Payload: req.Room})
	writeJSON(w, http.StatusOK, map[string]string{"zone": req.Zone, "status": "smoke-triggered"})
}

func (s *Server) handleAccessRequest(w http.ResponseWriter, r *http.Request) {
	var req access.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	timeout := 3 * time.Second
	if value := r.URL.Query().Get("timeout"); value != "" {
		if ms, err := strconv.Atoi(value); err == nil && ms > 0 {
			timeout = time.Duration(ms) * time.Millisecond
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	if err := s.access.Request(ctx, req, timeout); err != nil {
		writeJSON(w, http.StatusGatewayTimeout, map[string]string{"error": err.Error()})
		return
	}
	s.bus.Publish(event.Event{Type: "door.open", Zone: req.Zone, Payload: req.ID})
	writeJSON(w, http.StatusOK, map[string]string{"door": req.ID, "state": "open"})
}

func (s *Server) handleAccessConfirm(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.access.Confirm(req.ID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"door": req.ID, "state": "opening"})
}

func (s *Server) handleAccessManual(w http.ResponseWriter, r *http.Request) {
	var req access.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.access.ManualOpen(req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.bus.Publish(event.Event{Type: "door.manual", Zone: req.Zone, Payload: req.ID})
	writeJSON(w, http.StatusOK, map[string]string{"door": req.ID, "state": "open-manual"})
}

func (s *Server) handleAccessAuto(w http.ResponseWriter, _ *http.Request) {
	closed, err := s.access.RunAuto()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	for _, id := range closed {
		s.bus.Publish(event.Event{Type: "door.closed", Zone: id, Payload: id})
	}
	writeJSON(w, http.StatusOK, map[string]string{"closed_count": strconv.Itoa(len(closed))})
}

func (s *Server) handleAccessEvents(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.latch.Events(100))
}

func (s *Server) handleFirePowerOff(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Zone string `json:"zone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.actions.PowerOff(r.Context(), req.Zone); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"zone": req.Zone, "powered": "false"})
}

func (s *Server) handleFireReset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Zone string `json:"zone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.actions.PowerReset(r.Context(), req.Zone); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"zone": req.Zone, "powered": "true"})
}

func (s *Server) handleFireFault(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Zone  string `json:"zone"`
		Fault bool   `json:"fault"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.actions.SetFault(req.Zone, req.Fault); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"zone": req.Zone, "fault": strconv.FormatBool(req.Fault)})
}

func (s *Server) handleFireHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.actions.Health())
}

func (s *Server) handleFireHeartbeat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Zone string `json:"zone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.actions.Heartbeat(req.Zone); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"zone": req.Zone, "heartbeat": "ok"})
}

func (s *Server) handleAlarmConfirm(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Zone    string `json:"zone"`
		Timeout int    `json:"timeout"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	timeout := 3 * time.Second
	if req.Timeout > 0 {
		timeout = time.Duration(req.Timeout) * time.Millisecond
	}
	if err := s.mgr.Confirm(r.Context(), req.Zone, timeout); err != nil {
		writeJSON(w, http.StatusGatewayTimeout, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"zone": req.Zone, "state": "confirmed"})
}

func (s *Server) handleAlarmRestore(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Zone string `json:"zone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.mgr.Restore(r.Context(), req.Zone); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"zone": req.Zone, "state": "restored"})
}

func (s *Server) handleAlarmCounts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.mgr.Counts())
}

func (s *Server) handleAlarmRecover(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Snapshot []env.Env `json:"snapshot"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.mgr.Recover(r.Context(), req.Snapshot); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "recovered"})
}

func (s *Server) handleRecords(w http.ResponseWriter, _ *http.Request) {
	entries, err := s.rec.ReadAll()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func (s *Server) handleRecordHandles(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]int{"handles": s.rec.HandleCount()})
}

func (s *Server) handleRecordStats(w http.ResponseWriter, _ *http.Request) {
	stats, err := s.rec.Stats()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (s *Server) handleVideoCommand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Zone    string `json:"zone"`
		Command string `json:"command"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cam, err := s.link.Command(r.Context(), req.Zone, req.Command)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"camera": cam, "command": req.Command})
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming unsupported"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	ch, cancel := s.bus.Subscribe("env.updated", "env.smoke", "door.open", "door.manual", "door.closed")
	defer cancel()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			payload, _ := json.Marshal(ev)
			_, _ = w.Write([]byte("data: " + string(payload) + "\n\n"))
			flusher.Flush()
		}
	}
}
