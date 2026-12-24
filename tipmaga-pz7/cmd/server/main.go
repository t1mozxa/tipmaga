package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"tipmaga-pz7/internal/cache"
)

func main() {
	c := cache.New("localhost:6379")

	mux := http.NewServeMux()

	// SET: сохранить значение с TTL
	mux.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		value := r.URL.Query().Get("value")
		ttlStr := r.URL.Query().Get("ttl") // в секундах

		if key == "" || value == "" {
			http.Error(w, "key and value required", http.StatusBadRequest)
			return
		}

		ttl := 10 * time.Second // по умолчанию 10 секунд
		if ttlStr != "" {
			var ttlSec int
			fmt.Sscanf(ttlStr, "%d", &ttlSec)
			if ttlSec > 0 {
				ttl = time.Duration(ttlSec) * time.Second
			}
		}

		err := c.Set(key, value, ttl)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "OK: %s=%s (TTL %v)", key, value, ttl)
	})

	// GET: получить значение
	mux.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}

		val, err := c.Get(key)
		if err != nil {
			http.Error(w, "key not found", http.StatusNotFound)
			return
		}

		fmt.Fprintf(w, "VALUE: %s=%s", key, val)
	})

	// TTL: узнать время жизни ключа
	mux.HandleFunc("/ttl", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}

		ttl, err := c.TTL(key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "TTL for %s: %v", key, ttl)
	})

	// DELETE: удалить ключ
	mux.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}

		err := c.Delete(key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "DELETED: %s", key)
	})

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Redis cache is working!")
	})

	addr := ":8080"
	log.Printf("Listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
