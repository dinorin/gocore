package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gocore/internal/app"
)

type Router struct {
	registry *app.Registry
}

func NewRouter(registry *app.Registry) *Router {
	return &Router{registry: registry}
}

func (r *Router) RegisterRoutes() http.Handler {
	mux := chi.NewRouter()

	mux.Use(middleware.RequestID)
	mux.Use(middleware.RealIP)
	mux.Use(middleware.Logger)
	mux.Use(middleware.Recoverer)
	mux.Use(middleware.Timeout(60 * time.Second))

	mux.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte("OK"))
	})

	// --- DB Test Routes ---
	mux.Post("/api/v1/users", r.CreateUserHandler)
	mux.Get("/api/v1/users", r.ListUsersHandler)

	// Auth & OAuth
	mux.Get("/auth/google/login", r.GoogleLoginHandler)
	mux.Get("/auth/google/callback", r.GoogleCallbackHandler)

	return mux
}

func (r *Router) CreateUserHandler(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid Body", http.StatusBadRequest)
		return
	}

	repo := r.registry.GetUserRepo() // Lazy load DB & Repo
	user, err := repo.Create(req.Context(), input.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(user)
}

func (r *Router) ListUsersHandler(w http.ResponseWriter, req *http.Request) {
	repo := r.registry.GetUserRepo() // Lazy load DB & Repo
	users, err := repo.List(req.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(users)
}

func (r *Router) GoogleLoginHandler(w http.ResponseWriter, req *http.Request) {
	google := r.registry.GetGoogleAuth()
	url := google.GetAuthURL("state-random-token")
	http.Redirect(w, req, url, http.StatusTemporaryRedirect)
}

func (r *Router) GoogleCallbackHandler(w http.ResponseWriter, req *http.Request) {
	code := req.URL.Query().Get("code")
	google := r.registry.GetGoogleAuth()
	email, err := google.ExchangeCode(req.Context(), code)
	if err != nil {
		http.Error(w, "Failed", http.StatusInternalServerError)
		return
	}
	auth := r.registry.GetAuth()
	token, _ := auth.GenerateToken(email)
	w.Write([]byte("Email: " + email + "\nToken: " + token))
}

func (r *Router) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		tokenStr := req.Header.Get("Authorization")
		if tokenStr == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		auth := r.registry.GetAuth()
		_, err := auth.ValidateToken(tokenStr)
		if err != nil {
			http.Error(w, "Invalid Token", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, req)
	})
}
