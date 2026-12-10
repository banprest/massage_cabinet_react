package httpapi

import (
	"log"
	"net/http"
)

func handleUp(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("ok"))
	if err != nil {
		log.Printf("write /up response: %v", err)
	}
}
func NewRouter(db Pinger, version string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /up", handleUp)
	strict := NewStrictHandler(healthHandler{db: db, version: version}, nil)
	HandlerFromMux(strict, mux)
	return mux
}
