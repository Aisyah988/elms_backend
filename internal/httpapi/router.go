// Package httpapi berisi routing HTTP dan handler lintas-modul.
package httpapi

import (
	"encoding/json"
	"net/http"
)

// NewRouter membangun router utama. Endpoint domain ditambahkan per sprint.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	return mux
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
