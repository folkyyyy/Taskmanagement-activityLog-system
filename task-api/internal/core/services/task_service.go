package services

import (
	"fmt"
	"task-api/internal/core/domain"
	"task-api/internal/core/ports"
)

type taskService struct {
	taskRepo ports.TaskRepository
}

func NewTaskService(repo ports.TaskRepository) ports.TaskService {
	return &taskService{taskRepo: repo}
}

func (s *taskService) CreateTask(userID int, username string, title string, description string) error {
	task := &domain.Task{
		UserID:      userID,
		Title:       title,
		Description: description,
		Status:      "Pending",
	}

	if err := s.taskRepo.CreateTask(task); err != nil {
		return err
	}

	// เปลี่ยนจาก userID เป็น username ตรงนี้ครับ
	logEntry := &domain.ActivityLog{
		UserID:    userID,
		Username:  username,
		TaskTitle: title,
		Action:    "CREATE_TASK",
		Message:   "เพิ่ม task ใหม่",
		NewValue:  "",
	}

	return s.taskRepo.SaveLog(logEntry)
}

func (s *taskService) GetTasks(search string, status string) ([]domain.Task, error) {
	return s.taskRepo.GetAll(search, status)
}

func (s *taskService) UpdateTaskStatus(userID int, username string, taskID int, status string) error {
	// 1. เช็คก่อนว่า Task นี้มีจริงและเป็นของ User คนนี้ไหม
	task, err := s.taskRepo.GetByID(taskID)
	if err != nil || task.UserID != userID {
		return fmt.Errorf("task not found or unauthorized")
	}

	// 2. อัปเดตสถานะ
	task.Status = status
	if err := s.taskRepo.UpdateStatus(task); err != nil {
		return err
	}


	logEntry := &domain.ActivityLog{
		UserID:    userID,
		Username:  username,
		TaskTitle: task.Title,
		Action:    "UPDATE_STATUS",
		Message:   "เปลี่ยนสถานะ",
		NewValue:  status,
	}
	return s.taskRepo.SaveLog(logEntry)
}

func (s *taskService) EditTask(userID int, username string, taskID int, title string, description string) error {
	// 1. เช็คก่อนว่า Task นี้มีจริงและเป็นของ User คนนี้ไหม
	task, err := s.taskRepo.GetByID(taskID)
	if err != nil || task.UserID != userID {
		return fmt.Errorf("task not found or unauthorized")
	}

	// 2. อัปเดตสถานะ
	task.Title = title
	task.Description = description
	if err := s.taskRepo.EditTask(task); err != nil {
		return err
	}

	logEntry := &domain.ActivityLog{
		UserID:    userID,
		Username:  username,
		TaskTitle: task.Title,
		Action:    "EDIT_TASK",
		Message:   "แก้ไข task",
		NewValue:  "",
	}
	return s.taskRepo.SaveLog(logEntry)
}

func (s *taskService) DeleteTask(userID int, username string, taskID int) error {
	task, err := s.taskRepo.GetByID(taskID)
	if err != nil || task.UserID != userID {
		return fmt.Errorf("task not found or unauthorized")
	}

	if err := s.taskRepo.Delete(taskID); err != nil {
		return err
	}

	logEntry := &domain.ActivityLog{
		UserID:    userID,
		Username:  username,
		TaskTitle: task.Title,
		Action:    "DELETE_TASK",
		Message:   "ลบ task",
		NewValue:  "",
	}
	return s.taskRepo.SaveLog(logEntry)
}

func (s *taskService) GetRecentActivities() ([]domain.ActivityLog, error) {
	return s.taskRepo.GetLogs()
}

func (s *taskService) GetDashboard() (map[string]int, error) {
	return s.taskRepo.GetDashboard()
}