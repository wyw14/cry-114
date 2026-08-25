package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-114/internal/breakout"
	"github.com/wyw14/cry-114/internal/cooling"
	"github.com/wyw14/cry-114/internal/interlock"
	"github.com/wyw14/cry-114/internal/journal"
	"github.com/wyw14/cry-114/internal/ladle"
	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/mold"
	"github.com/wyw14/cry-114/internal/monitor"
	"github.com/wyw14/cry-114/internal/oscillation"
	"github.com/wyw14/cry-114/internal/quality"
	"github.com/wyw14/cry-114/internal/sequence"
	"github.com/wyw14/cry-114/internal/tundish"
	"github.com/wyw14/cry-114/internal/withdrawal"
)

type Dependencies struct {
	Clock         model.Clock
	Status        *monitor.Status
	Events        *monitor.EventFeed
	Journal       *journal.Store
	Snapshots     *journal.SnapshotStore
	Sequences     *sequence.Coordinator
	HeatChange    *sequence.HeatChange
	LadleChange   *sequence.LadleChange
	StrandStop    *sequence.StrandStop
	Tailouts      *sequence.Tailouts
	SlabQuality   *sequence.SlabQuality
	Ladles        *ladle.Controller
	Reservations  *tundish.Reservations
	TundishLevels *tundish.LevelMonitor
	MoldReceiver  *mold.Receiver
	MoldState     *mold.State
	MoldControl   *mold.Controller
	Oscillation   *oscillation.Controller
	Withdrawal    *withdrawal.Controller
	Manual        *withdrawal.Manual
	Routing       *withdrawal.Routing
	CoolingHeader *cooling.Header
	CoolingZones  *cooling.Zones
	Quality       *quality.Results
	Decoder       *quality.Decoder
	Detector      *breakout.Detector
	Breakout      *breakout.Coordinator
	Emergency     *withdrawal.Emergency
	Setpoints     *withdrawal.Setpoints
	Interlock     *interlock.Arbiter
}

type Server struct {
	deps   Dependencies
	webDir string
	router chi.Router
}

func NewServer(deps Dependencies, webDir string) (*Server, error) {
	if deps.Clock == nil || deps.Status == nil || deps.Sequences == nil || deps.MoldReceiver == nil || deps.Detector == nil {
		return nil, errors.New("api dependencies are incomplete")
	}
	if webDir == "" {
		return nil, errors.New("web directory is required")
	}
	server := &Server{deps: deps, webDir: webDir}
	server.router = server.routes()
	return server, nil
}

func (s *Server) routes() chi.Router {
	router := chi.NewRouter()
	router.Use(s.requestTiming)
	router.Get("/healthz", s.health)
	router.Get("/", s.redirectSequence)
	router.Get("/styles.css", func(writer http.ResponseWriter, request *http.Request) {
		http.ServeFile(writer, request, filepath.Join(s.webDir, "styles.css"))
	})
	router.Get("/app.js", func(writer http.ResponseWriter, request *http.Request) {
		http.ServeFile(writer, request, filepath.Join(s.webDir, "app.js"))
	})
	for _, page := range []string{"sequence", "ladle", "mold", "emergency"} {
		pageName := page
		router.Get("/"+pageName, func(writer http.ResponseWriter, request *http.Request) {
			http.ServeFile(writer, request, filepath.Join(s.webDir, pageName+".html"))
		})
	}
	router.Route("/api", func(api chi.Router) {
		api.Get("/sequences", s.listSequences)
		api.Post("/sequences", s.createSequence)
		api.Post("/sequences/{sequenceID}/transition", s.transitionSequence)
		api.Post("/sequences/{sequenceID}/heat", s.changeHeat)
		api.Get("/strands", s.listStrands)
		api.Post("/strands/{strandID}/stop", s.stopStrand)
		api.Get("/ladles", s.listLadles)
		api.Post("/ladles/change", s.beginLadleChange)
		api.Post("/ladles/change/{attemptID}/complete", s.completeLadleChange)
		api.Post("/ladles/change/{attemptID}/fail", s.failLadleChange)
		api.Get("/mold", s.listMold)
		api.Get("/mold/{strandID}", s.getMold)
		api.Post("/mold/samples", s.receiveMoldSample)
		api.Post("/mold/oscillation", s.applyOscillation)
		api.Get("/breakouts", s.listBreakouts)
		api.Post("/breakouts", s.detectBreakout)
		api.Post("/quality", s.applyQuality)
		api.Post("/quality/direct", s.applyQualityResult)
		api.Get("/quality", s.listQuality)
		api.Get("/cooling", s.listCooling)
		api.Post("/cooling", s.applyCooling)
		api.Get("/monitor", s.monitorSnapshot)
		api.Get("/events", s.readEvents)
		api.Get("/config", s.configSnapshot)
		api.Get("/tundish", s.listTundish)
		api.Post("/tundish", s.recordTundish)
		api.Post("/withdrawal/manual", s.manualAdjustment)
		api.Post("/withdrawal/manual/release", s.releaseManualAdjustment)
		api.Post("/sequences/{sequenceID}/tailout", s.startTailout)
		api.Get("/sequences/{sequenceID}/tailout", s.getTailout)
		api.Delete("/sequences/{sequenceID}/tailout", s.completeTailout)
		api.Get("/diagnostics", s.diagnostics)
	})
	return router
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) requestTiming(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		started := s.deps.Clock.Now()
		next.ServeHTTP(writer, request)
		_ = s.deps.Status.Set("http", true, "last request "+request.Method+" "+request.URL.Path+" in "+s.deps.Clock.Now().Sub(started).String())
	})
}

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	status := http.StatusOK
	if !s.deps.Status.Healthy() {
		status = http.StatusServiceUnavailable
	}
	writeJSON(writer, status, map[string]any{
		"healthy":    s.deps.Status.Healthy(),
		"started_at": s.deps.Status.StartedAt(),
		"status":     s.deps.Status.Snapshot(),
	})
}

func (s *Server) redirectSequence(writer http.ResponseWriter, request *http.Request) {
	http.Redirect(writer, request, "/sequence", http.StatusTemporaryRedirect)
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func readJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func writeError(writer http.ResponseWriter, status int, err error) {
	writeJSON(writer, status, map[string]any{"error": err.Error(), "at": time.Now().UTC()})
}
