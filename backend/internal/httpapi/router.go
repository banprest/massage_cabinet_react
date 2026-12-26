package httpapi

import (
	"log"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/banprest/massage_cabinet_react/backend/internal/ratelimit"
)

func handleUp(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("ok"))
	if err != nil {
		log.Printf("write /up response: %v", err)
	}
}
func NewRouter(
	db Pinger,
	version string,
	users authUsers,
	sessions *scs.SessionManager,
) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /up", handleUp)

	api := apiHandler{
		healthHandler: healthHandler{db: db, version: version},
		users:         users,
		sessions:      sessions,
	}

	strict := NewStrictHandler(api, []StrictMiddlewareFunc{api.requireUser})
	HandlerFromMux(strict, mux)
	return mux
}

func NewHandler(
	db Pinger,
	version string,
	users authUsers,
	sessions *scs.SessionManager,
	limiter *ratelimit.RateLimiter,
) http.Handler {
	mux := NewRouter(db, version, users, sessions)
	withSessions := sessions.LoadAndSave(mux)
	limited := limitLogin(withSessions, limiter)
	protection := http.NewCrossOriginProtection()
	return protection.Handler(limited)
}
