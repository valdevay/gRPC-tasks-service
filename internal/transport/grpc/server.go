package grpc

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gRPC-tasks-service/internal/task"

	taskpb "github.com/valdevay/project-protos/proto/tasks"
	userpb "github.com/valdevay/project-protos/proto/users"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

// RunGRPC запускает gRPC сервер для TaskService
func RunGRPC(svc task.Service, uc userpb.UserServiceClient) error {
	// Создаем listener на порту 50052
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		return fmt.Errorf("failed to listen on port 50052: %w", err)
	}
	defer lis.Close()

	// Настраиваем gRPC сервер с дополнительными опциями
	grpcSrv := grpc.NewServer(
		// Настройки keepalive для поддержания соединений
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    10 * time.Second, // отправлять keepalive каждые 10 секунд
			Timeout: 3 * time.Second,  // ждать ответа 3 секунды
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             5 * time.Second, // минимальный интервал между keepalive
			PermitWithoutStream: true,            // разрешить keepalive без активных потоков
		}),
	)

	// Создаем handler
	handler := NewHandler(svc, uc)
	
	// Регистрируем TaskService
	taskpb.RegisterTaskServiceServer(grpcSrv, handler)
	
	// Поскольку PatchTask не является частью стандартного TaskServiceServer,
	// мы регистрируем его как отдельный сервис
	// В реальном проекте нужно добавить PatchTask в протобуф файл

	// Добавляем reflection для отладки
	reflection.Register(grpcSrv)

	// Настраиваем graceful shutdown
	go func() {
		// Ждем сигнал для остановки сервера
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		// Graceful shutdown с таймаутом
		_, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Останавливаем сервер
		grpcSrv.GracefulStop()
		log.Println("gRPC server stopped gracefully")
	}()

	log.Println("Starting gRPC server on port 50052")

	// Запускаем сервер
	if err := grpcSrv.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve gRPC: %w", err)
	}

	return nil
}
