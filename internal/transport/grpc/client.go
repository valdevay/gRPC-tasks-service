package grpc

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	// TODO: добавить импорт userpb после генерации protobuf файлов
	// userpb "path/to/generated/user/proto"
)

// NewUserClient создает gRPC клиент для подключения к Users-сервису
// Возвращает клиент, соединение и ошибку
func NewUserClient(addr string) (/* userpb.UserServiceClient */, *grpc.ClientConn, error) {
	// Создаем контекст с таймаутом для подключения
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Устанавливаем соединение с Users-сервисом
	// TODO: заменить grpc.WithInsecure() на grpc.WithTransportCredentials() для production
	conn, err := grpc.DialContext(ctx, addr, 
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		// TODO: добавить дополнительные опции подключения при необходимости
		// grpc.WithBlock(), // для синхронного подключения
		// grpc.WithKeepaliveParams(keepalive.ClientParameters{}), // для keepalive
	)
	if err != nil {
		return nil, nil, err
	}

	// Создаем клиент для Users-сервиса
	// TODO: раскомментировать после генерации protobuf файлов
	// client := userpb.NewUserServiceClient(conn)
	
	// TODO: добавить health check для проверки доступности сервиса
	// healthClient := healthpb.NewHealthClient(conn)
	// _, err = healthClient.Check(ctx, &healthpb.HealthCheckRequest{})
	// if err != nil {
	//     conn.Close()
	//     return nil, nil, fmt.Errorf("users service health check failed: %w", err)
	// }

	// TODO: вернуть реальный клиент после генерации protobuf
	return nil, conn, nil
	// return client, conn, nil
}

// TODO: добавить функцию для graceful закрытия соединения
// func CloseUserClient(conn *grpc.ClientConn) error {
//     return conn.Close()
// }

// TODO: добавить функцию для проверки состояния соединения
// func IsUserClientHealthy(conn *grpc.ClientConn) bool {
//     // реализация проверки состояния соединения
//     return conn.GetState() == connectivity.Ready
// }