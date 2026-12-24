package storage

import (
	"path/filepath"
	"time"

	"blog-rest-api/internal/model"
)

func (s *Store) CreateComment(authorID, postID int, text string) (model.Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.hasUser(authorID) {
		return model.Comment{}, ErrUserNotFound
	}
	if _, err := s.findPost(postID); err != nil {
		return model.Comment{}, err
	}
	id := 1
	for _, c := range s.comments {
		id = max(id, c.ID+1)
	}
	comment := model.Comment{
		ID: id, AuthorID: authorID, PostID: postID,
		Text: text, CreatedAt: time.Now().UTC(),
	}
	if err := appendRecord(filepath.Join(s.dir, "comments.json"), &s.comments, comment); err != nil {
		return model.Comment{}, err
	}
	return comment, nil
}

func (s *Store) Comments(postID int) ([]model.Comment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, err := s.findPost(postID); err != nil {
		return nil, err
	}
	comments := []model.Comment{}
	for _, c := range s.comments {
		if c.PostID == postID {
			comments = append(comments, c)
		}
	}
	return comments, nil
}
