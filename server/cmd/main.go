package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/Shu045/Rezzolver/internal/config"
	"github.com/Shu045/Rezzolver/internal/database"
	"github.com/Shu045/Rezzolver/internal/db"
	"github.com/Shu045/Rezzolver/internal/handlers"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using environment variables")
	}
	pool, err := database.NewPostgres(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Panic("Failed to create database pool\n")
		return
	}
	defer pool.Close()
	queries := db.New(pool)

	oauth := config.GitHubOAuth()
	githubHandler := handlers.NewGitHubHandler(oauth, queries)

	http.HandleFunc("GET /login", githubHandler.Login)
	http.HandleFunc("GET /auth/github/callback", githubHandler.Callback)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
