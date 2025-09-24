package task

import "time"

// Task represents a task in the system
type Task struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Title     string    `json:"title" gorm:"not null"`
	IsDone    bool      `json:"is_done" gorm:"default:false"`
	UserID    uint      `json:"user_id" gorm:"not null;type:bigint"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
