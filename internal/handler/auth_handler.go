package handler

import (
	"errors"
	"net/http"
	"net/mail"
	"path"
	"strings"
	"unicode/utf8"

	"blog-rest-api/internal/logger"
	"blog-rest-api/internal/middleware"
	"blog-rest-api/internal/model"
	"blog-rest-api/internal/storage"
	"blog-rest-api/pkg/auth"
)

type API struct {
	store  *storage.Store
	tokens *auth.JWTManager
	events *logger.EventLogger
}

func NewRouter(store *storage.Store, tokens *auth.JWTManager, events *logger.EventLogger) http.Handler {
	api := &API{store: store, tokens: tokens, events: events}
	mux := http.NewServeMux()
	for _, prefix := range []string{"", "/api"} {
		route(mux, prefix+"/health", health, nil)
		route(mux, prefix+"/register", nil, api.register)
		route(mux, prefix+"/login", nil, api.login)
		route(mux, prefix+"/posts", api.posts, middleware.RequireAuth(tokens, api.createPost))
		route(mux, prefix+"/posts/{id}", api.postByID, nil)
		route(mux, prefix+"/posts/{id}/comments", api.comments, middleware.RequireAuth(tokens, api.createComment))
	}
	mux.HandleFunc("/", notFound)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Не даем ServeMux отправить HTML с перенаправлением для некорректного пути
		if path.Clean(r.URL.Path) != r.URL.Path {
			notFound(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
	return middleware.Logging(middleware.Recovery(handler))
}

func notFound(w http.ResponseWriter, r *http.Request) {
	middleware.WriteError(w, http.StatusNotFound, "маршрут не найден")
}

// Обработчик без метода возвращает ошибку 405 в формате JSON
func route(mux *http.ServeMux, path string, get, post http.HandlerFunc) {
	methods := []string{http.MethodOptions}
	if get != nil {
		mux.HandleFunc("GET "+path, get)
		methods = append(methods, http.MethodGet, http.MethodHead)
	}
	if post != nil {
		mux.HandleFunc("POST "+path, post)
		methods = append(methods, http.MethodPost)
	}
	allow := strings.Join(methods, ", ")
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		if r.Method == http.MethodOptions {
			middleware.WriteJSON(w, http.StatusOK, map[string][]string{"methods": methods})
			return
		}
		middleware.WriteError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
	})
}

func health(w http.ResponseWriter, r *http.Request) {
	middleware.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func validEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email && len(email) <= 254
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		credentials
		Username string `json:"username"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if n := utf8.RuneCountInString(req.Username); n < 3 || n > 50 {
		middleware.WriteError(w, http.StatusBadRequest, "username должен содержать от 3 до 50 символов")
		return
	}
	if !validEmail(req.Email) {
		middleware.WriteError(w, http.StatusBadRequest, "некорректный email")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if errors.Is(err, auth.ErrInvalidPassword) {
		middleware.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		handleError(w, err)
		return
	}
	user, err := a.store.CreateUser(req.Username, req.Email, hash)
	if err != nil {
		handleError(w, err)
		return
	}
	a.respondWithToken(w, http.StatusCreated, user)
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if !readJSON(w, r, &req) {
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(req.Email) || req.Password == "" {
		middleware.WriteError(w, http.StatusBadRequest, "укажите корректный email и пароль")
		return
	}
	user, hash, err := a.store.UserByEmail(req.Email)
	if err != nil && !errors.Is(err, storage.ErrUserNotFound) {
		handleError(w, err)
		return
	}
	if err != nil || !auth.CheckPassword(req.Password, hash) {
		middleware.WriteError(w, http.StatusUnauthorized, "неверный email или пароль")
		return
	}
	a.respondWithToken(w, http.StatusOK, user)
}

func (a *API) respondWithToken(w http.ResponseWriter, status int, user model.User) {
	token, err := a.tokens.GenerateToken(user.ID, user.Email)
	if err != nil {
		handleError(w, err)
		return
	}
	middleware.WriteJSON(w, status, struct {
		Token string     `json:"token"`
		User  model.User `json:"user"`
	}{Token: token, User: user})
}
