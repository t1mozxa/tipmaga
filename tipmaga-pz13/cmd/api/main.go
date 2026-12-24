package main

import (
	"fmt"
	"log"
	"net/http"
	"runtime"
	"sync"
	"time"

	_ "net/http/pprof"

	"tipmaga-pz13/internal/work"
)

var (
	mu      sync.Mutex
	counter int
)

func main() {
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "ok")
	})

	http.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		defer work.TimeIt("Fib(38)")()
		res := work.Fib(38)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "%d\n", res)
	})

	http.HandleFunc("/workfast", func(w http.ResponseWriter, r *http.Request) {
		defer work.TimeIt("FibFast(38)")()
		res := work.FibFast(38)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "%d\n", res)
	})

	http.HandleFunc("/alloc", func(w http.ResponseWriter, r *http.Request) {
		defer work.TimeIt("ConcatSlow(20000)")()
		s := work.ConcatSlow(20000)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "len=%d\n", len(s))
	})

	http.HandleFunc("/allocfast", func(w http.ResponseWriter, r *http.Request) {
		defer work.TimeIt("ConcatFast(20000)")()
		s := work.ConcatFast(20000)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "len=%d\n", len(s))
	})

	http.HandleFunc("/lock", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		counter++
		c := counter
		time.Sleep(20 * time.Millisecond)
		mu.Unlock()

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "counter=%d\n", c)
	})

	log.Println("Server on :8080")
	log.Println("pprof index: http://localhost:8080/debug/pprof/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
