package ports

import "task-api/internal/core/domain"

type UserRepository interface {
	Create(user *domain.User) error
	GetByUsername(username string) (*domain.User, error)
}

type AuthService interface {
	Register(username, password string) error
	Login(username, password string) (string, *domain.User, error)
}

type TaskRepository interface {
	CreateTask(task *domain.Task) error
	SaveLog(log *domain.ActivityLog) error
	GetByID(id int) (*domain.Task, error) // สำหรับเช็คก่อน Update/Delete
    GetAll(search string, status string) ([]domain.Task, error)
    UpdateStatus(task *domain.Task) error
	EditTask(task *domain.Task) error
    Delete(id int) error
	GetLogs() ([]domain.ActivityLog, error)
	GetDashboard() (map[string]int, error)	
}

type TaskService interface {
	CreateTask(userID int, username string, title string, description string) error
	GetTasks(search string, status string) ([]domain.Task, error)
    UpdateTaskStatus(userID int, username string, taskID int, status string) error
	EditTask(userID int, username string, taskID int, title string, description string) error
    DeleteTask(userID int, username string, taskID int) error
	GetRecentActivities() ([]domain.ActivityLog, error)
	GetDashboard() (map[string]int, error)
}