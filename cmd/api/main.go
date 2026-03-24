package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"soccer-manager/internal/db"
	"soccer-manager/internal/handlers"
	"soccer-manager/internal/services"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL environment variable is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default_unsafe_secret"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to PostgreSQL successfully")

	queries := db.New(pool)
	
	// Services
	authService := services.NewAuthService(pool, queries, jwtSecret)
	transferService := services.NewTransferService(pool, queries)

	// Handlers
	authHandler := handlers.NewAuthHandler(authService)
	teamHandler := handlers.NewTeamHandler(queries)
	playerHandler := handlers.NewPlayerHandler(queries)
	transferHandler := handlers.NewTransferHandler(transferService, queries)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/login", authHandler.Login)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(handlers.AuthMiddleware(jwtSecret))

			r.Route("/teams/mine", func(r chi.Router) {
				r.Get("/", teamHandler.GetMine)
				r.Put("/", teamHandler.UpdateMine)
			})

			r.Route("/players", func(r chi.Router) {
				r.Get("/", playerHandler.ListMine)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", playerHandler.GetByID)
					r.Put("/", playerHandler.UpdateMine)
				})
			})

			r.Route("/transfers", func(r chi.Router) {
				r.Get("/", transferHandler.ListActive)
				r.Post("/", transferHandler.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.Delete("/", transferHandler.Cancel)
					r.Post("/buy", transferHandler.Buy)
				})
			})
		})
	})

	log.Printf("Starting server on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server stopped: %v", err)
	}
}
