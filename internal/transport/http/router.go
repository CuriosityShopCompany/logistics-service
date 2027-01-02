package http

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Router struct {
	r *http.ServeMux
}

func New() *Router {
	router := &Router{
		r: http.NewServeMux(),
	}

	router.r.HandleFunc("GET /health", router.GetHealth)

	return router
}

func (router *Router) Serve() {
	log.Fatal(http.ListenAndServe(":8080", router.r))
}

func (router *Router) GetHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"healthy": "true",
		"time":    time.Now().Format(time.DateTime),
	})
}
