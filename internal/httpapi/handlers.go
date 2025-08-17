package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	"github.com/samalaou/go-search-svc/internal/search"
	"github.com/samalaou/go-search-svc/internal/telemetry"
)

type Server struct {
	svc *search.Service
	log *zap.Logger
}

func NewServer(svc *search.Service, log *zap.Logger) *Server { return &Server{svc: svc, log: log} }

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP, middleware.Recoverer)
	r.Use(s.metricsMiddleware)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Handle("/metrics", promhttp.Handler())

	r.Get("/items/{id}", s.getItem)
	r.Post("/items", s.postItem)
	r.Get("/search", s.search)

	return r
}

func (s *Server) getItem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	it, ok := s.svc.Get(id)
	if !ok { http.NotFound(w, r); return }
	writeJSON(w, http.StatusOK, it)
}

func (s *Server) postItem(w http.ResponseWriter, r *http.Request) {
	var it search.Item
	if err := json.NewDecoder(r.Body).Decode(&it); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest); return
	}
	if err := s.svc.Add(it); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest); return
	}
	writeJSON(w, http.StatusCreated, it)
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	writeJSON(w, http.StatusOK, s.svc.Search(q))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rr := &statusRecorder{ResponseWriter: w, code: 200}
		next.ServeHTTP(rr, r)
		route := r.URL.Path
		telemetry.ReqCounter.WithLabelValues(route, r.Method, http.StatusText(rr.code)).Inc()
		telemetry.ReqLatency.WithLabelValues(route, r.Method).Observe(time.Since(start).Seconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}
