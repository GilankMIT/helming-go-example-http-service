package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// /api returns a simple Hello, world! text response
	http.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		name := ""

		if hn, err := os.Hostname(); err == nil {
			name = hn
		} else {
			name = "unknown"
		}
		fmt.Fprintln(w, "Hello, world! from "+name)
	})

	// root redirects to /api
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api", http.StatusSeeOther)
	})

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
