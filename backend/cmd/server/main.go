package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"oci-backend/internal/auth"
	"oci-backend/internal/config"
	"oci-backend/internal/logger"
	"oci-backend/internal/registry"
	"oci-backend/internal/registrytree"
	"oci-backend/internal/service"
	"oci-backend/internal/session"
	"oci-backend/internal/transport"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, cfg.LogFormat)

	log.Infof("Starting OCI Registry Viewer backend")
	log.Infof("Registry URL: %s", cfg.RegistryURL)

	sessionStore := session.NewMemoryStore()

	authHandler := auth.NewAuthHandler(sessionStore, cfg.RegistryURL, cfg.RegistryUsername, cfg.RegistryPassword, log)

	creds := registry.Credentials{
		Username: cfg.RegistryUsername,
		Password: cfg.RegistryPassword,
	}

	client, err := registry.NewRegistryClient(cfg.RegistryURL, creds, log.Logger)
	if err != nil {
		log.Fatalf("Failed to create registry client: %v", err)
	}

	treeTraverser := registrytree.New(client, log)
	svc := service.NewRegistryServiceWithTree(client, treeTraverser, log, cfg.RegistryUsername, cfg.RegistryPassword)

	handler := transport.NewHandler(svc, log, cfg.RegistryURL, cfg.RegistryUsername, cfg.RegistryPassword)

	router := mux.NewRouter()

	router.Use(transport.CORSMiddleware)

	router.HandleFunc("/api/v1/auth/login", authHandler.Login).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/auth/logout", authHandler.Logout).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/auth/status", authHandler.Status).Methods(http.MethodGet)

	apiRouter := router.PathPrefix("/api/v1").Subrouter()
	apiRouter.Use(auth.AuthMiddleware(sessionStore, log))
	handler.RegisterRoutes(apiRouter)

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		log.Infof("Server starting on port %s", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Info("Server exited")
}
