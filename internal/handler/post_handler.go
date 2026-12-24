package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"blog-rest-api/internal/middleware"
	"blog-rest-api/internal/storage"
)

func (a *API) createPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	if req.Title == "" || utf8.RuneCountInString(req.Title) > 200 {
		middleware.WriteError(w, http.StatusBadRequest, "title должен содержать от 1 до 200 символов")
		return
	}
	if req.Content == "" {
		middleware.WriteError(w, http.StatusBadRequest, "content не может быть пустым")
		return
	}

	post, err := a.store.CreatePost(middleware.UserID(r), req.Title, req.Content)
	if err != nil {
		handleError(w, err)
		return
	}
	a.events.LogEvent(fmt.Sprintf("user %d created post %d", post.AuthorID, post.ID))
	middleware.WriteJSON(w, http.StatusCreated, post)
}

func (a *API) posts(w http.ResponseWriter, r *http.Request) {
	middleware.WriteJSON(w, http.StatusOK, a.store.Posts())
}

func (a *API) postByID(w http.ResponseWriter, r *http.Request) {
	id, ok := postID(w, r)
	if !ok {
		return
	}
	post, err := a.store.PostByID(id)
	if err != nil {
		handleError(w, err)
		return
	}
	middleware.WriteJSON(w, http.StatusOK, post)
}

const maxBodySize = 1 << 20

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(dst)
	if err == nil {
		err = decoder.Decode(new(json.RawMessage))
		if errors.Is(err, io.EOF) {
			return true
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		middleware.WriteError(w, http.StatusRequestEntityTooLarge, "тело запроса больше 1 МиБ")
	} else {
		middleware.WriteError(w, http.StatusBadRequest, "ожидается один JSON-объект с допустимыми полями")
	}
	return false
}

func postID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		middleware.WriteError(w, http.StatusBadRequest, "id поста должен быть положительным целым числом")
		return 0, false
	}
	return id, true
}

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, storage.ErrUserExists):
		middleware.WriteError(w, http.StatusConflict, err.Error())
	case errors.Is(err, storage.ErrPostNotFound):
		middleware.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, storage.ErrUserNotFound):
		middleware.WriteError(w, http.StatusUnauthorized, "пользователь токена не найден")
	default:
		log.Printf("Ошибка обработки запроса: %v", err)
		middleware.WriteError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
	}
}
