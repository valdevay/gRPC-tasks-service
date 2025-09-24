package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gRPC-tasks-service/internal/database"
	"gRPC-tasks-service/internal/task"
	transportgrpc "gRPC-tasks-service/internal/transport/grpc"
)

func main() {
	log.Println("Starting Tasks gRPC service...")

	// 1. Инициализация БД
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 2. Репозиторий и сервис задач
	repo := task.NewRepository(db)
	svc := task.NewService(repo)

	// 3. Клиент к Users-сервису
	userClient, conn, err := transportgrpc.NewUserClient("localhost:50051")
	if err != nil {
		log.Fatalf("Failed to connect to users service: %v", err)
	}
	defer transportgrpc.CloseUserClient(conn)

	// 4. Настройка graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Канал для получения сигналов ОС
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Запуск gRPC Tasks-сервиса в горутине
	go func() {
		if err := transportgrpc.RunGRPC(svc, userClient); err != nil {
			log.Fatalf("Tasks gRPC server error: %v", err)
		}
	}()

	log.Println("Tasks gRPC service started successfully")

	// Ожидание сигнала для остановки
	select {
	case sig := <-sigChan:
		log.Printf("Received signal %v, shutting down gracefully...", sig)
		cancel()

		// Даем время для graceful shutdown
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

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
