package main

import (
	"fmt"
	"log"
	"net/http"

	"forum/internal/db"
	"forum/internal/handlers"
	"forum/internal/repository"
)

func main() {
	database, err := db.Init("forum.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	userRepo := repository.NewUserRepo(database)
	sessionRepo := repository.NewSessionRepo(database)
	postRepo := repository.NewPostRepo(database)
	commentRepo := repository.NewCommentRepo(database)
	postLikeRepo := repository.NewPostLikeRepo(database)
	commentLikeRepo := repository.NewCommentLikeRepo(database)
	categoryRepo := repository.NewCategoryRepo(database)

	authHandler := handlers.NewAuthHandler(userRepo, sessionRepo)
	postHandler := handlers.NewPostHandler(postRepo, commentRepo, postLikeRepo, commentLikeRepo, categoryRepo)

	mux := http.NewServeMux()

	// Home
	mux.HandleFunc("GET /{$}", postHandler.HomePage)

	// Auth
	mux.HandleFunc("GET /login", authHandler.LoginPage)
	mux.HandleFunc("POST /login", authHandler.Login)
	mux.HandleFunc("GET /register", authHandler.RegisterPage)
	mux.HandleFunc("POST /register", authHandler.Register)
	mux.HandleFunc("POST /logout", authHandler.Logout)

	// Posts (require auth for creating)
	mux.HandleFunc("GET /new-post", handlers.RequireAuth(postHandler.NewPostPage))
	mux.HandleFunc("POST /new-post", handlers.RequireAuth(postHandler.CreatePost))
	mux.HandleFunc("POST /new-category", handlers.RequireAuth(postHandler.CreateCategory))
	mux.HandleFunc("GET /post/", postHandler.ViewPost)
	mux.HandleFunc("POST /post/", handlers.RequireAuth(postHandler.AddComment))
	mux.HandleFunc("POST /post/{id}/like", handlers.RequireAuth(postHandler.LikePost))
	mux.HandleFunc("POST /post/{id}/dislike", handlers.RequireAuth(postHandler.DislikePost))
	mux.HandleFunc("POST /post/{id}/delete", handlers.RequireAuth(postHandler.DeletePost))
	mux.HandleFunc("POST /comment/{id}/like", handlers.RequireAuth(postHandler.LikeComment))
	mux.HandleFunc("POST /comment/{id}/dislike", handlers.RequireAuth(postHandler.DislikeComment))

	// Catch-all: any route not matched above returns 404
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlers.RenderError(w, http.StatusNotFound, "Page Not Found", "The page you're looking for doesn't exist or has been moved.")
	})

	// Wrap all routes with session middleware
	handler := handlers.AuthMiddleware(sessionRepo, userRepo, mux)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
