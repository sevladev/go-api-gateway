package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

func main() {
	port := flag.Int("port", 3001, "port to listen on")
	name := flag.String("name", "backend", "server name")
	flag.Parse()

	var requestCount atomic.Uint64

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"server": *name,
		})
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		count := requestCount.Add(1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"server":     *name,
			"port":       *port,
			"path":       r.URL.Path,
			"request_id": r.Header.Get("X-Request-ID"),
			"request_nr": count,
		})
	})

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("[%s] listening on %s", *name, addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
