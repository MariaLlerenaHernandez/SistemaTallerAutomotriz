package api

import (
	"net/http"
	"sort"
	"sync"
	"time"
)

type routeStats struct {
	count  int64
	errors int64
	hist   []int64
}

type telemetry struct {
	mu      sync.Mutex
	started time.Time
	routes  map[string]*routeStats
}

func newTelemetry() *telemetry {
	return &telemetry{started: time.Now(), routes: map[string]*routeStats{}}
}

func (t *telemetry) record(route string, status int, d time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	st, ok := t.routes[route]
	if !ok {
		st = &routeStats{}
		t.routes[route] = st
	}
	st.count++
	if status >= 500 {
		st.errors++
	}
	if len(st.hist) < 2048 {
		st.hist = append(st.hist, d.Microseconds())
	}
}

func percentile(h []int64, p float64) float64 {
	if len(h) == 0 {
		return 0
	}
	cp := append([]int64(nil), h...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	idx := int(float64(len(cp)-1) * p)
	return float64(cp[idx]) / 1000.0
}

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (w *statusRecorder) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}

func (s *Server) measure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sr := &statusRecorder{ResponseWriter: w, code: 200}
		next.ServeHTTP(sr, r)
		route := r.Pattern
		if route == "" {
			route = r.Method + " " + r.URL.Path
		}
		s.telemetry.record(route, sr.code, time.Since(start))
	})
}

func (s *Server) telemetryReport(c *Ctx) error {
	s.telemetry.mu.Lock()
	defer s.telemetry.mu.Unlock()
	items := make([]map[string]any, 0, len(s.telemetry.routes))
	for route, st := range s.telemetry.routes {
		items = append(items, map[string]any{
			"route":  route,
			"count":  st.count,
			"errors": st.errors,
			"p50_ms": percentile(st.hist, 0.50),
			"p95_ms": percentile(st.hist, 0.95),
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i]["count"].(int64) > items[j]["count"].(int64) })
	return c.OK(map[string]any{
		"uptime_seconds": int64(time.Since(s.telemetry.started).Seconds()),
		"routes":         items,
	})
}
