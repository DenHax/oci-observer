package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"oci-backend/internal/registry"

	"github.com/gorilla/mux"
)

type RegistryHandler struct {
	registry.Registry
}

func NewRegistryHandler(reg registry.Registry) *RegistryHandler {
	return &RegistryHandler{Registry: reg}
}

func (h *RegistryHandler) GetTree(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	tree, err := h.ListRepositories(r.Context(), page, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tree)
}

func (h *RegistryHandler) GetNodeChildren(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	parentPath := vars["path"]

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	children, err := h.Registry.GetChildren(r.Context(), parentPath, page, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(children)
}

func SetupRoutes(router *mux.Router, reg registry.Registry) {
	handler := NewRegistryHandler(reg)
	router.HandleFunc("/api/v1/tree", handler.GetTree).Methods("GET")
	router.HandleFunc("/api/v1/tree/{path:.*}", handler.GetNodeChildren).Methods("GET")
}
