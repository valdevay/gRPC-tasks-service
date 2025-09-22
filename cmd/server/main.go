package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	// TODO: добавить импорты после создания соответствующих пакетов
	// "github.com/valdevay/tasks-service/internal/database"
	// "github.com/valdevay/tasks-service/internal/task"
	// transportgrpc "github.com/valdevay/tasks-service/internal/transport/grpc"
)

func main() {
	// TODO: добавить конфигурацию из переменных окружения или файла
	// config := loadConfig()

	// TODO: добавить инициализацию логгера
	// logger := initLogger(config.LogLevel)

	log.Println("Starting Tasks gRPC service...")

	// 1. Инициализация БД
	// TODO: раскомментировать после создания database пакета
	/*
		db, err := database.InitDB()
		if err != nil {
			log.Fatalf("Failed to initialize database: %v", err)
		}
		defer db.Close()
	*/

	// 2. Репозиторий и сервис задач
	// TODO: раскомментировать после создания task пакета
	/*
		repo := task.NewRepository(db)
		svc := task.NewService(repo)
	*/

	// 3. Клиент к Users-сервису
	// TODO: раскомментировать после создания transport/grpc пакета
	/*
		userClient, conn, err := transportgrpc.NewUserClient("localhost:50051")
		if err != nil {
			log.Fatalf("Failed to connect to users service: %v", err)
		}
		defer conn.Close()
	*/

	// 4. Настройка graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Канал для получения сигналов ОС
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Запуск gRPC Tasks-сервиса в горутине
	// TODO: раскомментировать после создания всех зависимостей
	/*
		go func() {
			if err := transportgrpc.RunGRPC(svc, userClient); err != nil {
				log.Fatalf("Tasks gRPC server error: %v", err)
			}
		}()
	*/

	// TODO: добавить health check endpoint
	// go func() {
	//     if err := startHealthServer(":8080"); err != nil {
	//         log.Fatalf("Health server error: %v", err)
	//     }
	// }()

	// TODO: добавить метрики endpoint
	// go func() {
	//     if err := startMetricsServer(":9090"); err != nil {
	//         log.Fatalf("Metrics server error: %v", err)
	//     }
	// }()

	log.Println("Tasks gRPC service started successfully")

	// Ожидание сигнала для остановки
	select {
	case sig := <-sigChan:
		log.Printf("Received signal %v, shutting down gracefully...", sig)
		cancel()

		// Даем время для graceful shutdown
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		// TODO: добавить graceful shutdown для всех компонентов
		// - остановка gRPC сервера
		// - закрытие соединений с БД
		// - закрытие соединений с другими сервисами

		select {
		case <-shutdownCtx.Done():
			log.Println("Shutdown timeout exceeded, forcing exit")
		case <-time.After(25 * time.Second):
			log.Println("Graceful shutdown completed")
		}

	case <-ctx.Done():
		log.Println("Context cancelled, shutting down...")
	}

	log.Println("Tasks gRPC service stopped")
}

// TODO: добавить функцию загрузки конфигурации
// func loadConfig() *Config {
//     // загрузка конфигурации из файла или переменных окружения
// }

// TODO: добавить функцию инициализации логгера
// func initLogger(level string) *log.Logger {
//     // настройка структурированного логирования
// }

// TODO: добавить health check сервер
// func startHealthServer(addr string) error {
//     // HTTP сервер для health check
// }

// TODO: добавить метрики сервер
// func startMetricsServer(addr string) error {
//     // HTTP сервер для Prometheus метрик
// }

// TODO: добавить структуру конфигурации
// type Config struct {
//     Database struct {
//         Host     string
//         Port     int
//         User     string
//         Password string
//         Name     string
//     }
//     GRPC struct {
//         Port int
//     }
//     UsersService struct {
//         Address string
//     }
//     LogLevel string
// }
