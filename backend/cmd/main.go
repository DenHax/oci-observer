package main

import (
	"log"
	"net/http"

	"oci-backend/api/handlers"
	"oci-backend/internal/config"
	"oci-backend/internal/registry"

	"github.com/gorilla/mux"
)

func main() {
	cfg := config.Load()

	reg := registry.NewZotClient(cfg.Registry.URL, cfg.Registry.Username, cfg.Registry.Password)

	router := mux.NewRouter()
	handlers.SetupRoutes(router, reg)

	log.Printf("Starting server on port %s", cfg.ServerPort)
	log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, router))
}
