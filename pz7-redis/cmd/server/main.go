package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"example.com/pz7-redis/internal/cache"
)

func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	c := cache.New(addr)
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	err := c.Ping(ctx)
	cancel()
	if err != nil {
		log.Printf("warning: Redis is not available yet: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /set", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		value := r.URL.Query().Get("value")
		if key == "" || value == "" {
			http.Error(w, "key and value required", http.StatusBadRequest)
			return
		}
		ttl := 10 * time.Second
		if rawTTL := r.URL.Query().Get("ttl"); rawTTL != "" {
			if d, err := time.ParseDuration(rawTTL); err == nil && d > 0 {
				ttl = d
			}
		}
		reqCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := c.Set(reqCtx, key, value, ttl); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "OK: %s=%s (TTL %s)", key, value, ttl)
	})

	mux.HandleFunc("GET /get", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}
		reqCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		val, err := c.Get(reqCtx, key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		fmt.Fprintf(w, "VALUE: %s=%s", key, val)
	})

	mux.HandleFunc("GET /ttl", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}
		reqCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		ttl, err := c.TTL(reqCtx, key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "TTL for %s: %v", key, ttl)
	})

	mux.HandleFunc("GET /product", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if id == "" {
			http.Error(w, "id required", http.StatusBadRequest)
			return
		}
		reqCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		val, hit, err := c.GetOrLoad(reqCtx, "product:"+id, 30*time.Second, func() (string, error) {
			time.Sleep(300 * time.Millisecond)
			return fmt.Sprintf("Product #%s from database", id), nil
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"key":   "product:" + id,
			"value": val,
			"cache": hit,
		})
	})

	appAddr := os.Getenv("APP_ADDR")
	if appAddr == "" {
		appAddr = ":8080"
	}
	log.Println("Listening on", appAddr)
	log.Fatal(http.ListenAndServe(appAddr, mux))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
