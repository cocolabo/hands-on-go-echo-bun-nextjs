package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	addr := ":8080"
	log.Printf("api starting on %s\n", addr)

	// ListenAndServe はブロッキングなので、これだけでOK
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
