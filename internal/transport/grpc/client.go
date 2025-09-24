package grpc

import (
	"context"
	"time"

	userpb "github.com/valdevay/project-protos/proto/users"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// NewUserClient создает gRPC клиент для подключения к Users-сервису
// Возвращает клиент, соединение и ошибку
func NewUserClient(addr string) (userpb.UserServiceClient, *grpc.ClientConn, error) {
	// Создаем контекст с таймаутом для подключения
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Устанавливаем соединение с Users-сервисом
	conn, err := grpc.DialContext(ctx, addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, nil, err
	}

	// Создаем клиент для Users-сервиса
	client := userpb.NewUserServiceClient(conn)

	return client, conn, nil
}

// CloseUserClient закрывает соединение с Users-сервисом
func CloseUserClient(conn *grpc.ClientConn) error {
	return conn.Close()
}
