// Carga HTTP contra un API ya levantado.
//
//	go run ./cmd/loadtest -url http://localhost:8080/api/health -n 500 -c 20
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	url := flag.String("url", "http://localhost:8080/api/health", "endpoint")
	n := flag.Int("n", 400, "total de peticiones")
	c := flag.Int("c", 20, "concurrencia")
	flag.Parse()

	lats := make([]time.Duration, *n)
	var idx atomic.Int64
	var fails atomic.Int64
	jobs := make(chan int)
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 5 * time.Second}
	start := time.Now()
	for i := 0; i < *c; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				t0 := time.Now()
				resp, err := client.Get(*url)
				d := time.Since(t0)
				if err != nil || resp.StatusCode >= 500 {
					fails.Add(1)
				}
				if resp != nil {
					_, _ = io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
				}
				lats[idx.Add(1)-1] = d
			}
		}()
	}
	for i := 0; i < *n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	elapsed := time.Since(start)
	sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })
	fmt.Printf("url=%s requests=%d errors=%d elapsed=%s rps=%.0f p50=%s p95=%s p99=%s\n",
		*url, *n, fails.Load(), elapsed.Round(time.Millisecond),
		float64(*n)/elapsed.Seconds(),
		lats[len(lats)/2].Round(time.Microsecond),
		lats[int(float64(len(lats)-1)*0.95)].Round(time.Microsecond),
		lats[int(float64(len(lats)-1)*0.99)].Round(time.Microsecond))
}
