package task

type Service interface {
	CreateTask(task Task) (Task, error)
	GetTask(id uint) (Task, error)
	UpdateTask(id uint, task Task) (Task, error)
	DeleteTask(id uint) error
	GetAllTasks() ([]Task, error)
	GetTasksByUserID(userID uint) ([]Task, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateTask(task Task) (Task, error) {
	return s.repo.CreateTask(task)
}

func (s *service) GetTask(id uint) (Task, error) {
	return s.repo.GetTask(id)
}

func (s *service) UpdateTask(id uint, task Task) (Task, error) {
	return s.repo.UpdateTask(id, task)
}

func (s *service) DeleteTask(id uint) error {
	return s.repo.DeleteTask(id)
}

func (s *service) GetAllTasks() ([]Task, error) {
	return s.repo.GetAllTasks()
}

func (s *service) GetTasksByUserID(userID uint) ([]Task, error) {
	return s.repo.GetTasksByUserID(userID)
}
