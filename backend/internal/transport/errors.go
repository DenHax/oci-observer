package transport

import (
	"encoding/json"
	"net/http"
)

type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code, message string, status int) {
	writeJSON(w, status, APIError{Code: code, Message: message})
}

func writeInvalidRegistryURL(w http.ResponseWriter, registryURL string) {
	writeError(w, "INVALID_REGISTRY_URL", "registry is not reachable: "+registryURL, http.StatusUnprocessableEntity)
}

func writeInvalidCredentials(w http.ResponseWriter) {
	writeError(w, "INVALID_CREDENTIALS", "invalid registry credentials", http.StatusUnauthorized)
}

func writeArtifactNotFound(w http.ResponseWriter, repo, tag string) {
	writeError(w, "ARTIFACT_NOT_FOUND", "artifact "+repo+":"+tag+" not found", http.StatusNotFound)
}

func writeIndexingNotReady(w http.ResponseWriter) {
	writeError(w, "INDEXING_NOT_READY", "data is still being processed, try again later", http.StatusConflict)
}

func writeBadRequest(w http.ResponseWriter, message string, details ...string) {
	err := APIError{Code: "BAD_REQUEST", Message: message}
	if len(details) > 0 && details[0] != "" {
		err.Details = details[0]
	}
	writeJSON(w, http.StatusBadRequest, err)
}

func writeUnauthorized(w http.ResponseWriter) {
	writeError(w, "UNAUTHORIZED", "authentication required", http.StatusUnauthorized)
}

func writeRegistryUnavailable(w http.ResponseWriter) {
	writeError(w, "REGISTRY_UNAVAILABLE", "registry is not available", http.StatusServiceUnavailable)
}

func writeInternalError(w http.ResponseWriter) {
	writeError(w, "INTERNAL_ERROR", "internal server error", http.StatusInternalServerError)
}
