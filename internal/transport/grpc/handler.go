
package grpc

import (
	"context"
	"fmt"

	// TODO: добавить импорты после генерации protobuf файлов
	// taskpb "github.com/valdevay/project-protos/proto/task"
	// userpb "github.com/valdevay/project-protos/proto/user"
	// "github.com/valdevay/tasks-service/internal/task"
)

// Handler реализует gRPC сервер для TaskService
type Handler struct {
	// TODO: добавить зависимости после создания соответствующих пакетов
	// svc        *task.Service
	// userClient userpb.UserServiceClient
	taskpb.UnimplementedTaskServiceServer // TODO: раскомментировать после генерации protobuf
}

// NewHandler создает новый экземпляр Handler
func NewHandler(/* svc *task.Service, uc userpb.UserServiceClient */) *Handler {
	return &Handler{
		// TODO: добавить инициализацию полей после создания зависимостей
		// svc:        svc,
		// userClient: uc,
	}
}

// CreateTask создает новую задачу
func (h *Handler) CreateTask(ctx context.Context, req /* *taskpb.CreateTaskRequest */) (/* *taskpb.CreateTaskResponse, */ error) {
	// TODO: раскомментировать после генерации protobuf и создания task.Service
	/*
	// 1. Проверить пользователя:
	if _, err := h.userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId}); err != nil {
		return nil, fmt.Errorf("user %d not found: %w", req.UserId, err)
	}
	
	// 2. Внутренняя логика:
	t, err := h.svc.CreateTask(task.Task{UserID: req.UserId, Title: req.Title})
	if err != nil {
		return nil, err
	}
	
	// 3. Ответ:
	return &taskpb.CreateTaskResponse{
		Task: &taskpb.Task{
			Id:     t.ID,
			UserId: t.UserID,
			Title:  t.Title,
			IsDone: t.IsDone,
		},
	}, nil
	*/
	
	// TODO: временная заглушка - удалить после реализации
	return fmt.Errorf("not implemented yet")
}

// GetTask получает задачу по ID
func (h *Handler) GetTask(ctx context.Context, req /* *taskpb.GetTaskRequest */) (/* *taskpb.GetTaskResponse, */ error) {
	// TODO: реализовать после создания task.Service
	/*
	// Получаем задачу из сервиса
	t, err := h.svc.GetTask(req.Id)
	if err != nil {
		return nil, err
	}
	
	// Возвращаем задачу
	return &taskpb.GetTaskResponse{
		Task: &taskpb.Task{
			Id:     t.ID,
			UserId: t.UserID,
			Title:  t.Title,
			IsDone: t.IsDone,
		},
	}, nil
	*/
	
	return fmt.Errorf("not implemented yet")
}

// ListTasks получает список всех задач
func (h *Handler) ListTasks(ctx context.Context, req /* *taskpb.ListTasksRequest */) (/* *taskpb.ListTasksResponse, */ error) {
	// TODO: реализовать после создания task.Service
	/*
	// Получаем список задач из сервиса
	tasks, err := h.svc.ListTasks()
	if err != nil {
		return nil, err
	}
	
	// Конвертируем в protobuf формат
	pbTasks := make([]*taskpb.Task, len(tasks))
	for i, t := range tasks {
		pbTasks[i] = &taskpb.Task{
			Id:     t.ID,
			UserId: t.UserID,
			Title:  t.Title,
			IsDone: t.IsDone,
		}
	}
	
	return &taskpb.ListTasksResponse{Tasks: pbTasks}, nil
	*/
	
	return fmt.Errorf("not implemented yet")
}

// ListTasksByUser получает список задач конкретного пользователя
func (h *Handler) ListTasksByUser(ctx context.Context, req /* *taskpb.ListTasksByUserRequest */) (/* *taskpb.ListTasksByUserResponse, */ error) {
	// TODO: реализовать после создания task.Service
	/*
	// Получаем список задач пользователя из сервиса
	tasks, err := h.svc.ListTasksByUser(req.UserId)
	if err != nil {
		return nil, err
	}
	
	// Конвертируем в protobuf формат
	pbTasks := make([]*taskpb.Task, len(tasks))
	for i, t := range tasks {
		pbTasks[i] = &taskpb.Task{
			Id:     t.ID,
			UserId: t.UserID,
			Title:  t.Title,
			IsDone: t.IsDone,
		}
	}
	
	return &taskpb.ListTasksByUserResponse{Tasks: pbTasks}, nil
	*/
	
	return fmt.Errorf("not implemented yet")
}

// UpdateTask обновляет существующую задачу
func (h *Handler) UpdateTask(ctx context.Context, req /* *taskpb.UpdateTaskRequest */) (/* *taskpb.UpdateTaskResponse, */ error) {
	// TODO: реализовать после создания task.Service
	/*
	// 1. Проверить пользователя (если требуется авторизация)
	if _, err := h.userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId}); err != nil {
		return nil, fmt.Errorf("user %d not found: %w", req.UserId, err)
	}
	
	// 2. Обновляем задачу
	t, err := h.svc.UpdateTask(task.Task{
		ID:     req.Id,
		UserID: req.UserId,
		Title:  req.Title,
		IsDone: req.IsDone,
	})
	if err != nil {
		return nil, err
	}
	
	// 3. Возвращаем обновленную задачу
	return &taskpb.UpdateTaskResponse{
		Task: &taskpb.Task{
			Id:     t.ID,
			UserId: t.UserID,
			Title:  t.Title,
			IsDone: t.IsDone,
		},
	}, nil
	*/
	
	return fmt.Errorf("not implemented yet")
}

// DeleteTask удаляет задачу
func (h *Handler) DeleteTask(ctx context.Context, req /* *taskpb.DeleteTaskRequest */) (/* *taskpb.DeleteTaskResponse, */ error) {
	// TODO: реализовать после создания task.Service
	/*
	// 1. Проверить пользователя (если требуется авторизация)
	// TODO: добавить проверку прав доступа к задаче
	
	// 2. Удаляем задачу
	err := h.svc.DeleteTask(req.Id)
	if err != nil {
		return nil, err
	}
	
	// 3. Возвращаем подтверждение
	return &taskpb.DeleteTaskResponse{Success: true}, nil
	*/
	
	return fmt.Errorf("not implemented yet")
}