package task

import (
	"gorm.io/gorm"
)

type Repository interface {
	CreateTask(task Task) (Task, error)
	GetTask(id uint) (Task, error)
	UpdateTask(id uint, task Task) (Task, error)
	DeleteTask(id uint) error
	GetAllTasks() ([]Task, error)
	GetTasksByUserID(userID uint) ([]Task, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateTask(task Task) (Task, error) {
	if err := r.db.Create(&task).Error; err != nil {
		return Task{}, err
	}
	return task, nil
}

func (r *repository) GetTask(id uint) (Task, error) {
	var task Task
	if err := r.db.First(&task, id).Error; err != nil {
		return Task{}, err
	}
	return task, nil
}

func (r *repository) UpdateTask(id uint, task Task) (Task, error) {
	var currentTask Task
	if err := r.db.First(&currentTask, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return Task{}, gorm.ErrRecordNotFound
		}
		return Task{}, err
	}

	// Обновляем только переданные поля
	if task.Title != "" {
		currentTask.Title = task.Title
	}
	currentTask.IsDone = task.IsDone
	
	if err := r.db.Save(&currentTask).Error; err != nil {
		return Task{}, err
	}
	return currentTask, nil
}

func (r *repository) DeleteTask(id uint) error {
	return r.db.Delete(&Task{}, id).Error
}

func (r *repository) GetAllTasks() ([]Task, error) {
	var tasks []Task
	if err := r.db.Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *repository) GetTasksByUserID(userID uint) ([]Task, error) {
	var tasks []Task
	if err := r.db.Where("user_id = ?", userID).Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}
