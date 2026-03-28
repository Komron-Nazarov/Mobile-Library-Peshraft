package main

import (
	"context"
	"fmt"
	"log"
	"mobile-library/config"
	"mobile-library/internal/handlers"
	"mobile-library/internal/middleware"
	"mobile-library/internal/repositories"
	"mobile-library/internal/services"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func main() {
	// 1. Config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// 3. DB
	db, err := repositories.NewDB(cfg.DBConnString())
	if err != nil {
		logger.Fatal("Failed to connect DB", zap.Error(err))
	}
	defer db.Close()

	// 4. Run migrations
	if err := runMigrations(db); err != nil {
		logger.Fatal("Migration failed", zap.Error(err))
	}

	// 5. Redis (исправлено приведение порта)
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Warn("Redis not available, continuing without cache", zap.Error(err))
	}

	// 6. Repositories
	userRepo := repositories.NewUserRepository(db)
	bookRepo := repositories.NewBookRepository(db)
	borrowRepo := repositories.NewBorrowRepository(db)
	favoriteRepo := repositories.NewFavoriteRepository(db)
	notifRepo := repositories.NewNotificationRepository(db)

	// 7. Services
	authService := services.NewAuthService(userRepo, cfg.JWTSecret)
	userService := services.NewUserService(userRepo)
	bookService := services.NewBookService(bookRepo)
	// Добавляем favoriteService, если его не было, либо прокидываем репо в хендлер осторожно
	borrowService := services.NewBorrowService(borrowRepo, bookRepo, notifRepo)
	notifService := services.NewNotificationService(notifRepo)

	// 8. Handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	bookHandler := handlers.NewBookHandler(bookService)
	borrowHandler := handlers.NewBorrowHandler(borrowService)
	// Внимание: проверь, принимает ли твой FavoriteHandler репозиторий или сервис!
	favHandler := handlers.NewFavoriteHandler(favoriteRepo)
	notifHandler := handlers.NewNotificationHandler(notifService)

	// 9. Gin Setup
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.LoggingMiddleware(logger))
	router.Use(middleware.ErrorHandler())
	router.Use(CORSMiddleware())

	// --- Routes ---

	// Public
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
	}

	publicBooks := router.Group("/books")
	{
		publicBooks.GET("", bookHandler.GetAll)
		publicBooks.GET("/:id", bookHandler.GetByID)
		publicBooks.GET("/search", bookHandler.Search)
	}

	// Protected
	authM := middleware.AuthMiddleware(cfg.JWTSecret)

	userGroup := router.Group("/user", authM)
	{
		userGroup.GET("/profile", userHandler.GetProfile)
		userGroup.PUT("/profile", userHandler.UpdateProfile)
		userGroup.PUT("/change-password", userHandler.ChangePassword)
		// Исправлен вызов метода
		userGroup.GET("/history", userHandler.GetHistory)
	}

	// Чтобы не конфликтовать с /books, используем другой путь или вкладываем в одну группу
	borrowGroup := router.Group("/borrow", authM)
	{
		borrowGroup.POST("/:id", borrowHandler.BorrowBook)
		borrowGroup.POST("/:id/return", borrowHandler.ReturnBook)
	}

	favGroup := router.Group("/favorites", authM)
	{
		favGroup.POST("/:book_id", favHandler.Add)
		favGroup.DELETE("/:book_id", favHandler.Remove)
		favGroup.GET("", favHandler.List)
	}

	notifGroup := router.Group("/notifications", authM)
	{
		notifGroup.GET("", notifHandler.List)
		notifGroup.PUT("/:id/read", notifHandler.MarkRead)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "timestamp": time.Now().Unix()})
	})

	// 10. Graceful Shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		logger.Info("Server starting", zap.String("port", cfg.ServerPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")
	ctxShut, cancelShut := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShut()
	if err := srv.Shutdown(ctxShut); err != nil {
		logger.Fatal("Server forced shutdown", zap.Error(err))
		// После srv.Shutdown(ctxShut)
		rdb.Close()
		logger.Info("Connections closed. Bye!")
	}
	logger.Info("Server stopped")
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// runMigrations исправлена: используется метод Exec через объект DB (зависит от того, как реализован repositories.DB)
func runMigrations(db *repositories.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY, name VARCHAR(100) NOT NULL,
			email VARCHAR(255) UNIQUE NOT NULL, phone VARCHAR(20) NOT NULL,
			password VARCHAR(255) NOT NULL, created_at TIMESTAMP DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS books (
			id SERIAL PRIMARY KEY, title VARCHAR(255) NOT NULL,
			author VARCHAR(255) NOT NULL, description TEXT,
			category VARCHAR(100), year INTEGER,
			available_copies INTEGER DEFAULT 0,
			image_url VARCHAR(500), created_at TIMESTAMP DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS borrows (
			id SERIAL PRIMARY KEY,
			user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
			book_id INTEGER REFERENCES books(id) ON DELETE CASCADE,
			borrow_date TIMESTAMP NOT NULL, due_date TIMESTAMP NOT NULL,
			return_date TIMESTAMP, status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS favorites (
			id SERIAL PRIMARY KEY,
			user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
			book_id INTEGER REFERENCES books(id) ON DELETE CASCADE,
			created_at TIMESTAMP DEFAULT NOW(),
			UNIQUE(user_id, book_id)
		);
		CREATE TABLE IF NOT EXISTS notifications (
			id SERIAL PRIMARY KEY,
			user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
			message TEXT NOT NULL, is_read BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_books_title ON books(title);
		CREATE INDEX IF NOT EXISTS idx_books_author ON books(author);
		CREATE INDEX IF NOT EXISTS idx_books_category ON books(category);
		CREATE INDEX IF NOT EXISTS idx_borrows_user ON borrows(user_id);
		CREATE INDEX IF NOT EXISTS idx_favorites_user ON favorites(user_id);
	`
	// Внимание: если поле db.conn приватное, тебе нужно добавить метод Exec в repositories/db.go
	return db.Exec(query)
}
