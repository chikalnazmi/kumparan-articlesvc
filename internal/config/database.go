package config

import "os"

func DatabaseURL() string {
	url := os.Getenv("DATABASE_URL")

	if url == "" {
		url = "postgres://postgres:postgres@localhost:5432/articlesvc?sslmode=disable"
	}

	return url
}
