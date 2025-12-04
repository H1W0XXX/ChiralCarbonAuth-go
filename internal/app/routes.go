package app

import "net/http"

// RegisterRoutes wires HTTP endpoints for the challenge API and static assets.
func RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("/", http.FileServer(http.Dir("./static")))
	mux.HandleFunc("/api/challenge/verify", handleVerify)
	mux.HandleFunc("/api/challenge/start", handleStart)
}
