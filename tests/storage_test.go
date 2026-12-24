package tests

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"blog-rest-api/internal/storage"
)

func TestConcurrentWrites(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	const count = 20
	var wg sync.WaitGroup
	for range count {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.CreateUser("alice", "alice@example.org", "hash")
			if err != nil && !errors.Is(err, storage.ErrUserExists) {
				t.Error(err)
			}
			if _, err := store.CreatePost(1, "Go", "Text"); err != nil {
				t.Error(err)
			}
			store.Posts()
		}()
	}
	wg.Wait()

	reloaded, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	second, err := reloaded.CreateUser("bob", "bob@example.org", "hash")
	if err != nil || second.ID != 2 {
		t.Fatalf("expected one existing user, got next id %d, error %v", second.ID, err)
	}
	posts := reloaded.Posts()
	if len(posts) != count {
		t.Fatalf("got %d posts, want %d", len(posts), count)
	}
	for i, post := range posts {
		if post.ID != i+1 {
			t.Fatalf("got post id %d, want %d", post.ID, i+1)
		}
	}
}

func TestCorruptFile(t *testing.T) {
	for _, data := range []string{"[", "null", "{}"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "users.json")
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := storage.Open(dir); err == nil {
			t.Fatalf("accepted invalid users.json: %q", data)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != data {
			t.Fatalf("invalid file was modified: %s, error %v", got, err)
		}
	}
}
