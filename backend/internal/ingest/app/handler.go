package app

import (
	"encoding/json"
	"net/http"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (handler *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.health)
	mux.HandleFunc("GET /readyz", handler.ready)
	mux.HandleFunc("POST /events", handler.acceptEvent)
	mux.HandleFunc("POST /events/batch", handler.acceptEventBatch)

	return mux
}

func (handler *Handler) health(responseWriter http.ResponseWriter, request *http.Request) {
	writeJSON(responseWriter, http.StatusOK, map[string]string{
		"service": "ingest",
		"status":  "ok",
	})
}

func (handler *Handler) ready(responseWriter http.ResponseWriter, request *http.Request) {
	writeJSON(responseWriter, http.StatusOK, map[string]string{
		"service": "ingest",
		"status":  "ready",
	})
}

func (handler *Handler) acceptEvent(responseWriter http.ResponseWriter, request *http.Request) {
	writeJSON(responseWriter, http.StatusAccepted, map[string]string{
		"status": "accepted",
	})
}

func (handler *Handler) acceptEventBatch(responseWriter http.ResponseWriter, request *http.Request) {
	writeJSON(responseWriter, http.StatusAccepted, map[string]string{
		"status": "accepted",
	})
}

func writeJSON(responseWriter http.ResponseWriter, statusCode int, body any) {
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(statusCode)
	_ = json.NewEncoder(responseWriter).Encode(body)
}
