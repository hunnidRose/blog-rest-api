package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"blog-rest-api/internal/middleware"
	"blog-rest-api/internal/model"
)

func (a *API) createComment(w http.ResponseWriter, r *http.Request) {
	id, ok := postID(w, r)
	if !ok {
		return
	}
	var req struct {
		Text    string `json:"text"`
		Content string `json:"content"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Text == "" {
		req.Text = req.Content
	} else if req.Content != "" {
		middleware.WriteError(w, http.StatusBadRequest, "укажите только одно из полей text или content")
		return
	}
	text := strings.TrimSpace(req.Text)
	if text == "" || utf8.RuneCountInString(text) > 1000 {
		middleware.WriteError(w, http.StatusBadRequest, "комментарий должен содержать от 1 до 1000 символов")
		return
	}

	comment, err := a.store.CreateComment(middleware.UserID(r), id, text)
	if err != nil {
		handleError(w, err)
		return
	}
	a.events.LogEvent(fmt.Sprintf("user %d created comment %d", comment.AuthorID, comment.ID))
	if strings.HasPrefix(r.URL.Path, "/api/") {
		middleware.WriteJSON(w, http.StatusCreated, asLegacy(comment))
		return
	}
	middleware.WriteJSON(w, http.StatusCreated, comment)
}

func (a *API) comments(w http.ResponseWriter, r *http.Request) {
	id, ok := postID(w, r)
	if !ok {
		return
	}
	comments, err := a.store.Comments(id)
	if err != nil {
		handleError(w, err)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		result := make([]legacyComment, len(comments))
		for i, comment := range comments {
			result[i] = asLegacy(comment)
		}
		middleware.WriteJSON(w, http.StatusOK, result)
		return
	}
	middleware.WriteJSON(w, http.StatusOK, comments)
}

// В примерах шаблона поле text называется content
type legacyComment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	AuthorID  int       `json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func asLegacy(c model.Comment) legacyComment {
	return legacyComment{
		ID: c.ID, PostID: c.PostID, AuthorID: c.AuthorID,
		Content: c.Text, CreatedAt: c.CreatedAt,
	}
}
