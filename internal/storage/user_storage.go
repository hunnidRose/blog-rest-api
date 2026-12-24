package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"blog-rest-api/internal/model"
)

var (
	ErrUserExists   = errors.New("email или username уже занят")
	ErrUserNotFound = errors.New("пользователь не найден")
	ErrPostNotFound = errors.New("пост не найден")
)

type Store struct {
	mu       sync.RWMutex
	dir      string
	users    []userRecord
	posts    []model.Post
	comments []model.Comment
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}

	s := &Store{dir: dir}
	if err := load(filepath.Join(dir, "users.json"), &s.users); err != nil {
		return nil, err
	}
	if err := load(filepath.Join(dir, "posts.json"), &s.posts); err != nil {
		return nil, err
	}
	if err := load(filepath.Join(dir, "comments.json"), &s.comments); err != nil {
		return nil, err
	}
	return s, nil
}

func load[T any](path string, records *[]T) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		*records = []T{}
		return save(path, *records)
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, records); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if *records == nil {
		return fmt.Errorf("%s: ожидается массив JSON", path)
	}
	return nil
}

// Обновляем срез только после успешной записи на диск
func appendRecord[T any](path string, records *[]T, item T) error {
	next := append(*records, item)
	if err := save(path, next); err != nil {
		return err
	}
	*records = next
	return nil
}

// Временный файл создаем рядом с исходным для атомарной замены
func save(path string, records any) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".blog-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(records); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// Хеш хранится только в записи на диске и не входит в публичную модель
type userRecord struct {
	model.User
	PasswordHash string `json:"password_hash"`
}

func (s *Store) CreateUser(username, email, hash string) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := 1
	for _, u := range s.users {
		if strings.EqualFold(u.Email, email) || strings.EqualFold(u.Username, username) {
			return model.User{}, ErrUserExists
		}
		id = max(id, u.ID+1)
	}

	user := model.User{ID: id, Username: username, Email: email, CreatedAt: time.Now().UTC()}
	record := userRecord{User: user, PasswordHash: hash}
	if err := appendRecord(filepath.Join(s.dir, "users.json"), &s.users, record); err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (s *Store) UserByEmail(email string) (model.User, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, u := range s.users {
		if strings.EqualFold(u.Email, email) {
			return u.User, u.PasswordHash, nil
		}
	}
	return model.User{}, "", ErrUserNotFound
}

func (s *Store) hasUser(id int) bool {
	for _, u := range s.users {
		if u.ID == id {
			return true
		}
	}
	return false
}
