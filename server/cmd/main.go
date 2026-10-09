package main

import (
	"log"
	"net/http"

	"github.com/Shu045/Rezzolver/internal/config"
	"github.com/Shu045/Rezzolver/internal/handlers"
	"github.com/joho/godotenv"
)

func main() {
	// ctx := context.Background()
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	oauth := config.GitHubOAuth()
	githubHandler := handlers.NewGitHubHandler(oauth)

	http.HandleFunc("GET /login", githubHandler.Login)
	http.HandleFunc("GET /auth/github/callback", githubHandler.Callback)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
