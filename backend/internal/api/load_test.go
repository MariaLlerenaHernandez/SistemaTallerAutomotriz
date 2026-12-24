package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Prueba de carga en proceso contra /api/health (sin PostgreSQL).
// 16 trabajadores × 50 peticiones. El log queda como evidencia de p50/p95.
func TestCargaSalud(t *testing.T) {
	s := New(nil, Config{
		JWTSecret:     []byte("carga-sigo-taller"),
		TokenTTL:      time.Hour,
		AllowedOrigin: "*",
		Location:      time.UTC,
	}, nil)
	h := s.Handler()

	const workers = 16
	const each = 50
	lats := make([]time.Duration, workers*each)
	var n atomic.Int64
	var fails atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < each; i++ {
				req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
				rr := httptest.NewRecorder()
				t0 := time.Now()
				h.ServeHTTP(rr, req)
				d := time.Since(t0)
				if rr.Code != http.StatusOK {
					fails.Add(1)
				}
				lats[n.Add(1)-1] = d
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)
	sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })
	p50 := lats[len(lats)/2]
	p95 := lats[int(float64(len(lats)-1)*0.95)]
	p99 := lats[int(float64(len(lats)-1)*0.99)]
	rps := float64(len(lats)) / elapsed.Seconds()
	us := func(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1000 }
	line := fmt.Sprintf("requests=%d errors=%d elapsed=%s rps=%.0f p50_us=%.1f p95_us=%.1f p99_us=%.1f",
		len(lats), fails.Load(), elapsed.Round(time.Millisecond), rps, us(p50), us(p95), us(p99))
	t.Log(line)
	if fails.Load() > 0 {
		t.Fatalf("la carga tuvo errores: %s", line)
	}
}
