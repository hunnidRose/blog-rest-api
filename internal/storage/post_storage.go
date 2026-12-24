package storage

import (
	"path/filepath"
	"slices"
	"time"

	"blog-rest-api/internal/model"
)

func (s *Store) CreatePost(authorID int, title, content string) (model.Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.hasUser(authorID) {
		return model.Post{}, ErrUserNotFound
	}
	id := 1
	for _, p := range s.posts {
		id = max(id, p.ID+1)
	}
	post := model.Post{
		ID: id, AuthorID: authorID, Title: title,
		Content: content, CreatedAt: time.Now().UTC(),
	}
	if err := appendRecord(filepath.Join(s.dir, "posts.json"), &s.posts, post); err != nil {
		return model.Post{}, err
	}
	return post, nil
}

func (s *Store) Posts() []model.Post {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return slices.Clone(s.posts)
}

func (s *Store) PostByID(id int) (model.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.findPost(id)
}

func (s *Store) findPost(id int) (model.Post, error) {
	for _, p := range s.posts {
		if p.ID == id {
			return p, nil
		}
	}
	return model.Post{}, ErrPostNotFound
}
