package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"substationmonitor/internal/access"
	"substationmonitor/internal/alarm"
	"substationmonitor/internal/console"
	"substationmonitor/internal/env"
	"substationmonitor/internal/event"
	"substationmonitor/internal/fire"
	"substationmonitor/internal/record"
	"substationmonitor/internal/video"
)

type Server struct {
	cfg        Config
	store      *env.Store
	mon        *env.Monitor
	mgr        *alarm.Manager
	dispatcher *alarm.Dispatcher
	access     *access.Access
	latch      *access.Latch
	link       *video.Linkage
	actions    *fire.Actions
	rec        *record.Recorder
	bus        *event.Bus
	view       *console.Console
	page       []byte
	httpSrv    *http.Server
}

func NewServer(cfg Config) (*Server, error) {
	store := env.NewStore()
	rec, err := record.NewRecorder(filepath.Join(cfg.DataDir, "records"))
	if err != nil {
		return nil, err
	}
	bus := event.NewBus()
	actions := fire.NewActions(rec)
	mgr := alarm.NewManager(store, actions, rec)
	dispatcher := alarm.NewDispatcher(mgr)
	link := video.NewLinkage(rec)
	latch := access.NewLatch(store, link)
	mon := env.NewMonitor(store, dispatcher, rec)
	view := console.NewConsole(store, mgr, latch, link, actions, rec, bus)
	page, err := os.ReadFile("web/console.html")
	if err != nil {
		return nil, fmt.Errorf("web/console.html not found: %w", err)
	}
	server := &Server{
		cfg:        cfg,
		store:      store,
		mon:        mon,
		mgr:        mgr,
		dispatcher: dispatcher,
		access:     access.NewAccess(latch),
		latch:      latch,
		link:       link,
		actions:    actions,
		rec:        rec,
		bus:        bus,
		view:       view,
		page:       page,
	}
	if err := server.seed(); err != nil {
		return nil, err
	}
	return server, nil
}

func (s *Server) seed() error {
	for _, zone := range []string{"z1", "z2", "z3", "z4"} {
		if err := s.actions.Register(zone); err != nil {
			return err
		}
	}
	for _, cam := range []video.Camera{
		{ID: "cam-z1", Zone: "z1", Name: "主变区", Online: true},
		{ID: "cam-z2", Zone: "z2", Name: "电容器室", Online: true},
		{ID: "cam-z3", Zone: "z3", Name: "高压室", Online: true},
		{ID: "cam-z4", Zone: "z4", Name: "电缆层", Online: true},
	} {
		if err := s.link.RegisterCamera(cam); err != nil {
			return err
		}
	}
	ctx := context.Background()
	base := []env.Env{
		{ID: "sensor-z1", Zone: "z1", Room: "主变室", Temp: 28.4, Humidity: 62.0},
		{ID: "sensor-z2", Zone: "z2", Room: "电容器室", Temp: 30.1, Humidity: 58.0},
		{ID: "sensor-z3", Zone: "z3", Room: "高压室", Temp: 27.6, Humidity: 55.0},
		{ID: "sensor-z4", Zone: "z4", Room: "电缆层", Temp: 31.2, Humidity: 70.0},
	}
	for i := range base {
		base[i].UpdatedAt = time.Now()
	}
	return s.mon.SampleBatch(ctx, base)
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/v1/version", s.handleVersion)
	mux.HandleFunc("/api/v1/console", s.handleConsole)
	mux.HandleFunc("/api/v1/console/zone", s.handleConsoleZone)
	mux.HandleFunc("/api/v1/env/zones", s.handleZones)
	mux.HandleFunc("/api/v1/env/sample", s.handleSample)
	mux.HandleFunc("/api/v1/env/history", s.handleEnvHistory)
	mux.HandleFunc("/api/v1/env/stats", s.handleEnvStats)
	mux.HandleFunc("/api/v1/smoke", s.handleSmoke)
	mux.HandleFunc("/api/v1/access/request", s.handleAccessRequest)
	mux.HandleFunc("/api/v1/access/confirm", s.handleAccessConfirm)
	mux.HandleFunc("/api/v1/access/manual", s.handleAccessManual)
	mux.HandleFunc("/api/v1/access/auto", s.handleAccessAuto)
	mux.HandleFunc("/api/v1/access/events", s.handleAccessEvents)
	mux.HandleFunc("/api/v1/fire/poweroff", s.handleFirePowerOff)
	mux.HandleFunc("/api/v1/fire/reset", s.handleFireReset)
	mux.HandleFunc("/api/v1/fire/fault", s.handleFireFault)
	mux.HandleFunc("/api/v1/fire/health", s.handleFireHealth)
	mux.HandleFunc("/api/v1/fire/heartbeat", s.handleFireHeartbeat)
	mux.HandleFunc("/api/v1/alarm/confirm", s.handleAlarmConfirm)
	mux.HandleFunc("/api/v1/alarm/restore", s.handleAlarmRestore)
	mux.HandleFunc("/api/v1/alarm/counts", s.handleAlarmCounts)
	mux.HandleFunc("/api/v1/alarm/recover", s.handleAlarmRecover)
	mux.HandleFunc("/api/v1/record", s.handleRecords)
	mux.HandleFunc("/api/v1/record/handles", s.handleRecordHandles)
	mux.HandleFunc("/api/v1/record/stats", s.handleRecordStats)
	mux.HandleFunc("/api/v1/video/command", s.handleVideoCommand)
	mux.HandleFunc("/ws/console", s.handleStream)
	mux.HandleFunc("/", s.handlePage)
	return withLogging(mux)
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

func (s *Server) Start(ctx context.Context) error {
	s.httpSrv = &http.Server{Addr: s.cfg.Addr, Handler: s.Routes()}
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.httpSrv.ListenAndServe()
	}()
	periodic := make(chan error, 1)
	go func() {
		periodic <- s.runPeriodic(ctx)
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.httpSrv.Shutdown(shutdownCtx)
		return nil
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	case err := <-periodic:
		return err
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
