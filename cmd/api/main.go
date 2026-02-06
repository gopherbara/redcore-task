package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os/signal"
	"redcore-task/internal/handler"
	"redcore-task/internal/repository"
	"redcore-task/internal/repository/postgres_storage"
	"redcore-task/internal/service"
	"redcore-task/internal/usecase"
	"syscall"
	"time"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	_ "github.com/lib/pq"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if cfg.PostgresDSN == "" {
		log.Fatalf("POSTGRES_DSN is required")
	}

	db := initDatabase(cfg)
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Error closing database connection: %v", err)
		}
	}()

	articleRepo := initArticleRepository(cfg, db)
	authorRepo := initAuthorRepository(db)

	articleHandler := initArticleHandler(articleRepo, authorRepo)
	authorHandler := initAuthorHandler(authorRepo)

	router := setupRouter(articleHandler, authorHandler)

	runServer(ctx, cfg.Port, router)
}

func initArticleRepository(cfg *Config, db *sql.DB) repository.ArticleRepository {
	articleRepo := postgres_storage.NewPostgresArticleStorage(db)

	if cfg.EnableRetry {
		return postgres_storage.NewRetryArticleDecorator(articleRepo, cfg.RetryMaxAttempts, cfg.RetryDelay)
	}

	return articleRepo
}

func initAuthorRepository(db *sql.DB) repository.AuthorRepository {
	return postgres_storage.NewPostgresAuthorStorage(db)
}

func initDatabase(cfg *Config) *sql.DB {
	var err error

	db, err := sql.Open("postgres", cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("Failed to open PostgreSQL connection: %v", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("Failed to ping PostgreSQL: %v", err)
	}

	return db
}

func initArticleHandler(articleRepo repository.ArticleRepository, authorRepo repository.AuthorRepository) *handler.ArticleHandler {
	articleService := service.NewArticleService(articleRepo, authorRepo)
	articleUseCase := usecase.NewArticleUseCase(articleService)

	return handler.NewArticleHandler(articleUseCase)
}

func initAuthorHandler(authorRepo repository.AuthorRepository) *handler.AuthorHandler {
	authorService := service.NewAuthorService(authorRepo)
	authorUseCase := usecase.NewAuthorUseCase(authorService)

	return handler.NewAuthorHandler(authorUseCase)
}

func setupRouter(articleHandler *handler.ArticleHandler, authorHandler *handler.AuthorHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	articleHandler.RegisterRoutes(r)
	authorHandler.RegisterRoutes(r)

	return r
}

func runServer(ctx context.Context, port string, handler http.Handler) {
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server shutdown error: %v", err)
	}
}
