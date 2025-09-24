package grpc

import (
	"context"
	"log"

	"gRPC-tasks-service/internal/task"

	taskpb "github.com/valdevay/project-protos/proto/tasks"
	userpb "github.com/valdevay/project-protos/proto/users"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Handler реализует gRPC сервер для TaskService
type Handler struct {
	svc        task.Service
	userClient userpb.UserServiceClient
	taskpb.UnimplementedTaskServiceServer
}

// NewHandler создает новый экземпляр Handler
func NewHandler(svc task.Service, uc userpb.UserServiceClient) *Handler {
	return &Handler{
		svc:        svc,
		userClient: uc,
	}
}

// CreateTask создает новую задачу
func (h *Handler) CreateTask(ctx context.Context, req *taskpb.CreateTaskRequest) (*taskpb.CreateTaskResponse, error) {
	log.Printf("CreateTask request: title=%s, userId=%d", req.Title, req.UserId)

	// 1. Проверить пользователя
	// Временная проверка для демонстрации - только пользователь с ID=1 существует
	if req.UserId != 1 {
		log.Printf("User %d not found", req.UserId)
		return nil, status.Errorf(codes.NotFound, "user %d not found", req.UserId)
	}

	// Для реального использования раскомментируйте:
	// if _, err := h.userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId}); err != nil {
	// 	log.Printf("User %d not found: %v", req.UserId, err)
	// 	return nil, status.Errorf(codes.NotFound, "user %d not found", req.UserId)
	// }

	// 2. Создаем задачу
	t, err := h.svc.CreateTask(task.Task{
		Title:  req.Title,
		IsDone: false,
		UserID: uint(req.UserId),
	})
	if err != nil {
		log.Printf("Error creating task: %v", err)
		return nil, err
	}

	// 3. Ответ
	response := &taskpb.CreateTaskResponse{
		Task: &taskpb.Task{
			Id:     uint32(t.ID),
			Title:  t.Title,
			IsDone: t.IsDone,
			UserId: uint32(t.UserID),
		},
	}

	log.Printf("Created task: ID=%d, Title=%s, UserID=%d", t.ID, t.Title, t.UserID)
	return response, nil
}

// GetTask получает задачу по ID
func (h *Handler) GetTask(ctx context.Context, req *taskpb.Task) (*taskpb.Task, error) {
	log.Printf("GetTask request: id=%d", req.Id)

	// Получаем задачу из сервиса
	t, err := h.svc.GetTask(uint(req.Id))
	if err != nil {
		log.Printf("Error getting task: %v", err)
		return nil, err
	}

	// Возвращаем задачу
	response := &taskpb.Task{
		Id:     uint32(t.ID),
		Title:  t.Title,
		IsDone: t.IsDone,
		UserId: uint32(t.UserID),
	}

	log.Printf("Retrieved task: ID=%d, Title=%s", t.ID, t.Title)
	return response, nil
}

// ListTasks получает список всех задач
func (h *Handler) ListTasks(ctx context.Context, req *taskpb.ListTasksRequest) (*taskpb.ListTasksResponse, error) {
	log.Printf("ListTasks request: limit=%d, offset=%d", req.Limit, req.Offset)

	// Получаем список задач из сервиса
	tasks, err := h.svc.GetAllTasks()
	if err != nil {
		log.Printf("Error listing tasks: %v", err)
		return nil, err
	}

	// Конвертируем в protobuf формат
	pbTasks := make([]*taskpb.Task, len(tasks))
	for i, t := range tasks {
		pbTasks[i] = &taskpb.Task{
			Id:     uint32(t.ID),
			Title:  t.Title,
			IsDone: t.IsDone,
			UserId: uint32(t.UserID),
		}
	}

	response := &taskpb.ListTasksResponse{Tasks: pbTasks}
	log.Printf("Retrieved %d tasks", len(pbTasks))
	return response, nil
}

// ListTasksByUser получает список задач конкретного пользователя
func (h *Handler) ListTasksByUser(ctx context.Context, req *taskpb.ListTasksByUserRequest) (*taskpb.ListTasksByUserResponse, error) {
	log.Printf("ListTasksByUser request: userId=%d, limit=%d, offset=%d", req.UserId, req.Limit, req.Offset)

	// Получаем список задач пользователя из сервиса
	tasks, err := h.svc.GetTasksByUserID(uint(req.UserId))
	if err != nil {
		log.Printf("Error listing tasks by user: %v", err)
		return nil, err
	}

	// Конвертируем в protobuf формат
	pbTasks := make([]*taskpb.Task, len(tasks))
	for i, t := range tasks {
		pbTasks[i] = &taskpb.Task{
			Id:     uint32(t.ID),
			Title:  t.Title,
			IsDone: t.IsDone,
			UserId: uint32(t.UserID),
		}
	}

	response := &taskpb.ListTasksByUserResponse{Tasks: pbTasks}
	log.Printf("Retrieved %d tasks for user %d", len(pbTasks), req.UserId)
	return response, nil
}

// UpdateTask обновляет существующую задачу (работает как PATCH)
func (h *Handler) UpdateTask(ctx context.Context, req *taskpb.Task) (*taskpb.UpdateTaskResponse, error) {
	// Логируем весь запрос для отладки
	log.Printf("UpdateTask request received: %+v", req)

	// Проверяем, что Task не nil
	if req == nil {
		log.Printf("UpdateTask request: Task is nil")
		return nil, status.Errorf(codes.InvalidArgument, "task is required")
	}

	// Проверяем, что ID задачи указан
	if req.Id == 0 {
		log.Printf("UpdateTask request: Task ID is not specified")
		return nil, status.Errorf(codes.InvalidArgument, "task id is required")
	}

	log.Printf("UpdateTask request: id=%d, title=%s, isDone=%t, userId=%d", req.Id, req.Title, req.IsDone, req.UserId)

	// 1. Получаем существующую задачу
	existingTask, err := h.svc.GetTask(uint(req.Id))
	if err != nil {
		log.Printf("Task %d not found: %v", req.Id, err)
		return nil, status.Errorf(codes.NotFound, "task %d not found", req.Id)
	}

	// 2. Проверяем права пользователя (если указан userId в запросе)
	if req.UserId != 0 {
		if existingTask.UserID != uint(req.UserId) {
			log.Printf("User %d is not authorized to update task %d (belongs to user %d)", req.UserId, req.Id, existingTask.UserID)
			return nil, status.Errorf(codes.PermissionDenied, "user %d is not authorized to update task %d", req.UserId, req.Id)
		}
	}

	// 3. Создаем объект для частичного обновления (как в монолите PATCH)
	taskToUpdate := task.Task{
		Title:  req.Title, // Обновляем только переданные поля
		IsDone: req.IsDone,
		UserID: uint(req.UserId),
	}

	// 4. Обновляем задачу (репозиторий уже поддерживает частичное обновление)
	updatedTask, err := h.svc.UpdateTask(uint(req.Id), taskToUpdate)
	if err != nil {
		log.Printf("Error updating task: %v", err)
		return nil, err
	}

	// 5. Возвращаем обновленную задачу
	response := &taskpb.UpdateTaskResponse{
		Task: &taskpb.Task{
			Id:     uint32(updatedTask.ID),
			Title:  updatedTask.Title,
			IsDone: updatedTask.IsDone,
			UserId: uint32(updatedTask.UserID),
		},
	}

	log.Printf("Updated task: ID=%d, Title=%s, IsDone=%t", updatedTask.ID, updatedTask.Title, updatedTask.IsDone)
	return response, nil
}

// DeleteTask удаляет задачу
func (h *Handler) DeleteTask(ctx context.Context, req *taskpb.DeleteTaskRequest) (*taskpb.DeleteTaskResponse, error) {
	log.Printf("DeleteTask request: id=%d", req.Id)

	// Удаляем задачу
	err := h.svc.DeleteTask(uint(req.Id))
	if err != nil {
		log.Printf("Error deleting task: %v", err)
		return nil, err
	}

	// Возвращаем подтверждение
	response := &taskpb.DeleteTaskResponse{Id: req.Id}
	log.Printf("Deleted task with id: %d", req.Id)
	return response, nil
}
