package main

import (
	"forum/internal/api"
	"forum/internal/config"
	"forum/internal/repositories"
	"forum/internal/services"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

// main is the entry point: loads config, wires all dependencies, and starts the HTTP server.
func main() {
	// 1. Load the .env file
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Fatal("❌ error loading .env file")
	}

	// 2. Initialize the database
	db := config.InitDB()
	defer db.Close()

	/*
		3. Dependency injection
		db → repositories → services → handlers
	*/
	userRepository := repositories.NewUserRepository(db)
	sessionRepository := repositories.NewSessionRepository(db)
	postRepository := repositories.NewPostRepository(db)
	commentRepository := repositories.NewCommentRepository(db)
	categoryRepository := repositories.NewCategoryRepository(db)
	reactionRepository := repositories.NewReactionRepository(db)

	userService := services.NewUserService(userRepository)
	authService := services.NewAuthService(userRepository, sessionRepository)
	reactionService := services.NewReactionService(reactionRepository)
	postService := services.NewPostService(postRepository, reactionService)
	commentService := services.NewCommentService(commentRepository, reactionService)
	categoryService := services.NewCategoryService(categoryRepository)
	messageRepository := repositories.NewMessageRepository(db)
	messageService := services.NewMessageService(messageRepository)

	/*
		4. Register routes
		Creates handlers and middleware, returns the HTTP router.
	*/
	router := api.Router(
		userService,
		authService,
		postService,
		commentService,
		categoryService,
		reactionService,
		messageService)

	// 5. Start the server
	addr := ":" + os.Getenv("SERVER_PORT")
	if addr == ":" {
		addr = ":8087" // default value, overridden by SERVER_PORT in .env
	}
	log.Printf("Server start → http://localhost%s\n", addr)
	err := http.ListenAndServe(addr, router)
	if err != nil {
		log.Fatal("❌ error trying to run the server: ", err)
	}
}
