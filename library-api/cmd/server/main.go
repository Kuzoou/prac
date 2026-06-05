package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"library-api/internal/config"
	"library-api/internal/database"
	"library-api/internal/handlers"
	"library-api/internal/repository"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.LoadConfig()

	// Настраиваем логгер
	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	logger.Info("Запускаем API сервер библиотеки",
		"порт", cfg.Port,
		"путь базы данных", cfg.DBPath,
		"env", cfg.EnvMode,
	)

	// Подключаемся к базе данных
	db, err := database.NewDB(cfg.DBPath)
	if err != nil {
		logger.Error("Не удалось подключиться к базе данных", "ошибка", err)
		os.Exit(1)
	}
	defer db.Close()

	// Выполняем миграции
	if err := db.RunMigrations(); err != nil {
		logger.Error("Ошибка в выполнении миграций", "ошибка", err)
		os.Exit(1)
	}

	// Создаем репозитории
	bookRepo := repository.NewBookRepository(db.DB)
	userRepo := repository.NewUserRepository(db.DB)
	issueRepo := repository.NewIssueRepository(db.DB)

	// Создаем хендлеры
	bookHandler := handlers.NewBookHandler(bookRepo, logger)
	userHandler := handlers.NewUserHandler(userRepo, logger)
	issueHandler := handlers.NewIssueHandler(issueRepo, logger)

	// Создаем главный маршрутизатор
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"статус": "ok",
			"время":  time.Now().Format(time.RFC3339),
		})
	})

	// Подключаем маршруты - каждый РОВНО ОДИН раз
	mux.Handle("/books", bookHandler.Router())
	mux.Handle("/books/", bookHandler.Router())
	mux.Handle("/users", userHandler.Router())
	mux.Handle("/users/", userHandler.Router())
	mux.Handle("/issues", issueHandler.Router())  // GET /issues и POST /issues
	mux.Handle("/returns", issueHandler.Router()) // POST /returns — ВАЖНО ДОБАВИТЬ!

	// Добавляем middleware
	handler := handlers.LoggingMiddleware(logger)(mux)
	handler = handlers.CORSMiddleware(handler)

	// Создаем HTTP-сервер
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запускаем сервер в горутине
	go func() {
		logger.Info("Сервер прослушивается", "адрес", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Сервер упал", "ошибка", err)
			os.Exit(1)
		}
	}()

	// Ожидаем сигнал завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Закрываем сервер")

	// Даем время на завершение текущих запросов
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Вынужденная остановка", "ошибка", err)
		os.Exit(1)
	}

	logger.Info("Сервер остановлен")
}
