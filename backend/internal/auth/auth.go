package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"oci-backend/internal/logger"
	"oci-backend/internal/registry"
	"oci-backend/internal/session"
)

var DefaultSessionTTL = 24 * time.Hour

func writeJSONError(w http.ResponseWriter, code, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"code":    code,
		"message": message,
	})
}

type LoginRequest struct {
	Registry string `json:"registry"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	SessionID string `json:"session_id"`
	Username  string `json:"username"`
	Registry  string `json:"registry"`
	ExpiresAt int64  `json:"expires_at"`
}

type StatusResponse struct {
	Authenticated bool   `json:"authenticated"`
	Username      string `json:"username,omitempty"`
	Registry      string `json:"registry,omitempty"`
	ExpiresAt     int64  `json:"expires_at,omitempty"`
}

type AuthHandler struct {
	sessionStore session.SessionStore
	registryURL  string
	defaultUser  string
	defaultPass  string
	logger       *logger.Logger
}

func NewAuthHandler(sessionStore session.SessionStore, registryURL, defaultUser, defaultPass string, logger *logger.Logger) *AuthHandler {
	return &AuthHandler{
		sessionStore: sessionStore,
		registryURL:  registryURL,
		defaultUser:  defaultUser,
		defaultPass:  defaultPass,
		logger:       logger,
	}
}

// Login authenticates against a registry and creates a session
// @Summary      Login to registry
// @Description  Authenticates against a registry and creates a session
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body  LoginRequest  true  "Login credentials"
// @Success      200  {object}  LoginResponse
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      503  {object}  map[string]string
// @Router       /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to decode login request: %v", err)
		writeJSONError(w, "BAD_REQUEST", "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" {
		h.logger.WithContext(ctx).Errorf("Username is required")
		writeJSONError(w, "BAD_REQUEST", "username is required", http.StatusBadRequest)
		return
	}
	if req.Password == "" {
		h.logger.WithContext(ctx).Errorf("Password is required")
		writeJSONError(w, "BAD_REQUEST", "password is required", http.StatusBadRequest)
		return
	}
	if req.Registry == "" {
		h.logger.WithContext(ctx).Errorf("Registry is required")
		writeJSONError(w, "BAD_REQUEST", "registry is required", http.StatusBadRequest)
		return
	}

	if err := h.validateCredentials(ctx, req.Registry, req.Username, req.Password); err != nil {
		h.logger.WithContext(ctx).Errorf("Invalid credentials for user %s: %v", req.Username, err)

		if errors.Is(err, registry.ErrRegistryUnavailable) {
			writeJSONError(w, "REGISTRY_UNAVAILABLE", "registry is not reachable: "+req.Registry, http.StatusServiceUnavailable)
			return
		}
		if errors.Is(err, registry.ErrInvalidCredentials) {
			writeJSONError(w, "INVALID_CREDENTIALS", "invalid registry credentials", http.StatusUnauthorized)
			return
		}

		writeJSONError(w, "INVALID_CREDENTIALS", "invalid credentials", http.StatusUnauthorized)
		return
	}

	sess, err := h.sessionStore.Create(ctx, req.Username, req.Username, req.Password, req.Registry, DefaultSessionTTL)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to create session: %v", err)
		writeJSONError(w, "INTERNAL_ERROR", "failed to create session", http.StatusInternalServerError)
		return
	}

	h.logger.WithContext(ctx).Infof("User %s logged in successfully", req.Username)

	resp := LoginResponse{
		SessionID: sess.ID,
		Username:  sess.Username,
		Registry:  sess.Registry,
		ExpiresAt: sess.ExpiresAt.Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Logout terminates a session
// @Summary      Logout
// @Description  Terminates a session by session ID
// @Tags         auth
// @Produce      json
// @Param        X-Session-ID  header  string  true  "Session ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sessionID := r.Header.Get("X-Session-ID")
	if sessionID == "" {
		writeJSONError(w, "BAD_REQUEST", "session ID required", http.StatusBadRequest)
		return
	}

	if err := h.sessionStore.Delete(ctx, sessionID); err != nil {
		h.logger.WithContext(ctx).Errorf("Failed to delete session: %v", err)
		writeJSONError(w, "INTERNAL_ERROR", "failed to logout", http.StatusInternalServerError)
		return
	}

	h.logger.WithContext(ctx).Infof("Session %s logged out", sessionID)

	writeJSONError(w, "OK", "logged out", http.StatusOK)
}

// Status returns the current authentication status
// @Summary      Auth status
// @Description  Returns the authentication status of the current session
// @Tags         auth
// @Produce      json
// @Param        X-Session-ID  header  string  false  "Session ID"
// @Success      200  {object}  StatusResponse
// @Router       /auth/status [get]
func (h *AuthHandler) Status(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sessionID := r.Header.Get("X-Session-ID")
	if sessionID == "" {
		resp := StatusResponse{Authenticated: false}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
		return
	}

	sess, err := h.sessionStore.Validate(ctx, sessionID)
	if err != nil {
		resp := StatusResponse{Authenticated: false}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
		return
	}

	resp := StatusResponse{
		Authenticated: true,
		Username:      sess.Username,
		Registry:      sess.Registry,
		ExpiresAt:     sess.ExpiresAt.Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *AuthHandler) validateCredentials(ctx context.Context, registryURL, username, password string) error {
	creds := registry.Credentials{
		Username: username,
		Password: password,
	}

	client, err := registry.NewRegistryClient(registryURL, creds, h.logger.Logger)
	if err != nil {
		return fmt.Errorf("failed to create registry client: %w", err)
	}

	// Test the connection by making a simple API call
	// Use a timeout to avoid hanging
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Try to list repositories to verify the connection works
	_, err = client.ListRepositories(ctx)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("connection timeout: registry %s is not reachable: %w", registryURL, registry.ErrRegistryUnavailable)
		}
		if errors.Is(err, registry.ErrInvalidCredentials) || errors.Is(err, registry.ErrRegistryUnavailable) {
			return err
		}
		return fmt.Errorf("connection failed: %w", err)
	}

	return nil
}

func AuthMiddleware(sessionStore session.SessionStore, logger *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			sessionID := r.Header.Get("X-Session-ID")
			if sessionID == "" {
				writeJSONError(w, "UNAUTHORIZED", "authorization required", http.StatusUnauthorized)
				return
			}

			sess, err := sessionStore.Validate(ctx, sessionID)
			if err != nil {
				logger.WithContext(ctx).Debugf("Invalid session: %v", err)
				writeJSONError(w, "UNAUTHORIZED", "invalid or expired session", http.StatusUnauthorized)
				return
			}

			ctx = context.WithValue(ctx, "session", sess)
			ctx = context.WithValue(ctx, "session_id", sessionID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetSessionFromContext(ctx context.Context) (*session.Session, bool) {
	sess, ok := ctx.Value("session").(*session.Session)
	return sess, ok
}

func GetSessionIDFromContext(ctx context.Context) (string, bool) {
	sessionID, ok := ctx.Value("session_id").(string)
	return sessionID, ok
}

var ErrNotAuthenticated = errors.New("not authenticated")
