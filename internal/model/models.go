package model

import (
	"errors"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Post struct {
	ID        int       `json:"id"`
	AuthorID  int       `json:"author_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	AuthorID  int       `json:"author_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

type Config struct {
	Address   string
	DataDir   string
	LogFile   string
	JWTSecret string
}

func LoadConfig() (Config, error) {
	values, err := godotenv.Read(".env")
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, errors.New("файл .env не найден, скопируйте .env.example в .env и задайте JWT_SECRET")
	}
	if err != nil {
		return Config{}, errors.New("не удалось прочитать .env, проверьте права доступа и формат файла")
	}
	secret := strings.TrimSpace(values["JWT_SECRET"])
	if secret == "" {
		return Config{}, errors.New("задайте JWT_SECRET в файле .env")
	}

	// Адрес и пути можно переопределить при запуске контейнера
	get := func(name, fallback string) string {
		if value := os.Getenv(name); value != "" {
			return value
		}
		if value := values[name]; value != "" {
			return value
		}
		return fallback
	}
	port, err := strconv.Atoi(get("SERVER_PORT", "8080"))
	if err != nil || port < 1 || port > 65535 {
		return Config{}, errors.New("SERVER_PORT должен быть от 1 до 65535")
	}
	return Config{
		Address:   net.JoinHostPort(get("SERVER_HOST", "0.0.0.0"), strconv.Itoa(port)),
		DataDir:   get("DATA_DIR", "./data"),
		LogFile:   get("LOGS_FILE", "./logs.txt"),
		JWTSecret: secret,
	}, nil
}
