package grpc

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	// TODO: добавить импорты после генерации protobuf файлов
	// taskpb "github.com/valdevay/project-protos/proto/task"
	// userpb "github.com/valdevay/project-protos/proto/user"
	// "github.com/valdevay/tasks-service/internal/task"
)

// RunGRPC запускает gRPC сервер для TaskService
func RunGRPC( /* svc *task.Service, uc userpb.UserServiceClient */ ) error {
	// TODO: добавить параметры после создания зависимостей
	// func RunGRPC(svc *task.Service, uc userpb.UserServiceClient) error {

	// Создаем listener на порту 50052
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		return fmt.Errorf("failed to listen on port 50052: %w", err)
	}
	defer lis.Close()

	// Настраиваем gRPC сервер с дополнительными опциями
	grpcSrv := grpc.NewServer(
		// TODO: добавить TLS настройки для production
		// grpc.Creds(credentials.NewTLS(tlsConfig)),

		// Настройки keepalive для поддержания соединений
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    10 * time.Second, // отправлять keepalive каждые 10 секунд
			Timeout: 3 * time.Second,  // ждать ответа 3 секунды
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             5 * time.Second, // минимальный интервал между keepalive
			PermitWithoutStream: true,            // разрешить keepalive без активных потоков
		}),

		// TODO: добавить дополнительные middleware при необходимости
		// grpc.UnaryInterceptor(unaryInterceptor),
		// grpc.StreamInterceptor(streamInterceptor),
	)

	// Создаем handler
	handler := NewHandler( /* svc, uc */ ) // TODO: передать реальные параметры

	// Регистрируем TaskService
	// TODO: раскомментировать после генерации protobuf файлов
	// taskpb.RegisterTaskServiceServer(grpcSrv, handler)

	// Добавляем reflection для отладки (можно убрать в production)
	// TODO: убрать reflection в production
	// reflection.Register(grpcSrv)

	// Настраиваем graceful shutdown
	go func() {
		// Ждем сигнал для остановки сервера
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		// Graceful shutdown с таймаутом
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Останавливаем сервер
		grpcSrv.GracefulStop()

		// TODO: добавить логирование
		// log.Info("gRPC server stopped gracefully")
	}()

	// TODO: добавить логирование запуска
	// log.Info("Starting gRPC server on port 50052")

	// Запускаем сервер
	if err := grpcSrv.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve gRPC: %w", err)
	}

	return nil
}

// TODO: добавить функцию для создания TLS конфигурации
// func createTLSConfig() (*tls.Config, error) {
//     // реализация TLS конфигурации для production
// }

// TODO: добавить middleware для логирования
// func unaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
//     // логирование запросов
//     return handler(ctx, req)
// }

// func streamInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
//     // логирование stream запросов
//     return handler(srv, ss)
// }

// TODO: добавить функцию для health check
// func (s *Server) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
//     // реализация health check
// }
