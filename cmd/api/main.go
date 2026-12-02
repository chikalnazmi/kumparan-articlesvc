package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"kumparan-articlesvc/internal/config"
	"kumparan-articlesvc/internal/database"
	"kumparan-articlesvc/internal/handler"
	"kumparan-articlesvc/internal/repository"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	db, err := database.Open(ctx, config.DatabaseURL())
	cancel()

	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}
	defer db.Close()

	articleRepository := repository.NewArticleRepository(db)
	articleHandler := handler.NewArticleHandler(articleRepository)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /articles", articleHandler.Create)
	mux.HandleFunc("GET /articles", articleHandler.List)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Berhasil terhubung ke PostgreSQL!")
	log.Println("Server berjalan di http://localhost:8080")

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Server gagal berjalan: %v", err)
	}
}
