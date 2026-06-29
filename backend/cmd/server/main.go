// @title           OCI Registry Viewer API
// @version         1.0
// @description     HTTP API for viewing and analyzing OCI registries
// @host            localhost:8080
// @BasePath        /api/v1
// @schemes         http https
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
	"oci-backend/internal/cache"
	"oci-backend/internal/config"
	"oci-backend/internal/logger"
	"oci-backend/internal/registry"
	"oci-backend/internal/registrytree"
	"oci-backend/internal/service"
	"oci-backend/internal/session"
	"oci-backend/internal/transport"

	httpSwagger "github.com/swaggo/http-swagger"

	_ "oci-backend/docs/swagger"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, cfg.LogFormat)

	log.Infof("Starting OCI Registry Viewer backend")
	log.Infof("Registry URL: %s", cfg.RegistryURL)

	sessionStore := session.NewMemoryStore()

	authHandler := auth.NewAuthHandler(sessionStore, cfg.RegistryURL, cfg.RegistryUsername, cfg.RegistryPassword, log)

	dummyClient, _ := registry.NewRegistryClient("dummy", registry.Credentials{}, log.Logger)

	treeTraverser := registrytree.New(dummyClient, log)
	svc := service.NewRegistryServiceWithTree(dummyClient, treeTraverser, log, cfg.RegistryUsername, cfg.RegistryPassword)

	cacheConfig, err := cache.NewConfig()
	if err != nil {
		log.Fatalf("Failed to create cache config: %v", err)
	}

	cacheManager, err := cache.NewCache(cacheConfig, log.Logger)
	if err != nil {
		log.Fatalf("Failed to create cache: %v", err)
	}
	defer cacheManager.Close()

	artifactSvc := service.NewArtifactService(cacheManager, log.Logger)

	handler := transport.NewHandler(svc, artifactSvc, log)

	go func() {
		if err := cacheManager.Cleanup(cacheConfig.TTL); err != nil {
			log.Warnf("Cache cleanup error: %v", err)
		}
	}()

	router := mux.NewRouter()

	router.Use(transport.CORSMiddleware)

	router.HandleFunc("/api/v1/auth/login", authHandler.Login).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/auth/logout", authHandler.Logout).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/auth/status", authHandler.Status).Methods(http.MethodGet)

	apiRouter := router.PathPrefix("/api/v1").Subrouter()
	apiRouter.Use(auth.AuthMiddleware(sessionStore, log))
	handler.RegisterRoutes(apiRouter)

	router.PathPrefix("/api/v1/docs/").Handler(httpSwagger.Handler(
		httpSwagger.URL("/api/v1/docs/doc.json"),
	))

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	if cfg.StaticPath != "" {
		fs := http.Dir(cfg.StaticPath)
		fileServer := http.FileServer(fs)

		router.PathPrefix("/").Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path

			f, err := fs.Open(path)
			if err == nil {
				f.Close()
				fileServer.ServeHTTP(w, r)
				return
			}

			indexFile, err := fs.Open("index.html")
			if err != nil {
				http.NotFound(w, r)
				return
			}
			defer indexFile.Close()

			http.ServeFile(w, r, cfg.StaticPath+"/index.html")
		}))

		log.Infof("Serving static files from: %s", cfg.StaticPath)
	}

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
