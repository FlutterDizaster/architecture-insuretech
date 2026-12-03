package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

const (
	bufSize = 32 << 10
	keepFor = 10 * time.Second
)

var (
	requests atomic.Int64

	mu     sync.Mutex
	recent [][]byte
)

// Буфер запроса живёт keepFor, поэтому память пода растёт вместе с RPS.
func remember() {
	buf := make([]byte, bufSize)
	for i := range buf {
		buf[i] = 1
	}
	mu.Lock()
	recent = append(recent, buf)
	mu.Unlock()

	time.AfterFunc(keepFor, func() {
		mu.Lock()
		recent[0] = nil
		recent = recent[1:]
		mu.Unlock()
	})
}

func main() {
	pod, _ := os.Hostname()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		requests.Add(1)
		remember()
		fmt.Fprintln(w, pod)
	})

	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "# HELP http_requests_total Number of GET / requests.")
		fmt.Fprintln(w, "# TYPE http_requests_total counter")
		fmt.Fprintf(w, "http_requests_total %d\n", requests.Load())
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
