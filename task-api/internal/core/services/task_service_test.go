package services

import (
	"errors"
	"testing"
	"task-api/internal/core/domain"
)

// จำลองฐานข้อมูล (Mock Repository) สำหรับการทดสอบ
type mockTaskRepo struct {
	tasks map[int]*domain.Task
}

func newMockTaskRepo() *mockTaskRepo {
	return &mockTaskRepo{
		tasks: map[int]*domain.Task{
			// สร้างข้อมูลสมมติ: Task ID 1 เป็นของ User ID 100
			1: {ID: 1, UserID: 100, Title: "Task 1", Status: "Pending"},
		},
	}
}

func (m *mockTaskRepo) GetByID(id int) (*domain.Task, error) {
	if task, exists := m.tasks[id]; exists {
		return task, nil
	}
	return nil, errors.New("not found")
}

func (m *mockTaskRepo) UpdateStatus(task *domain.Task) error {
	m.tasks[task.ID].Status = task.Status
	return nil
}

func (m *mockTaskRepo) SaveLog(log *domain.ActivityLog) error {
	return nil // สมมติว่าบันทึกสำเร็จ
}

// Implement functions อื่นๆ ให้ครบตาม interface (แต่ปล่อยว่างไว้เพราะไม่ได้ใช้ทดสอบตรงนี้)
func (m *mockTaskRepo) CreateTask(task *domain.Task) error { return nil }
func (m *mockTaskRepo) GetAll(search string, status string) ([]domain.Task, error) { return nil, nil }
func (m *mockTaskRepo) EditTask(task *domain.Task) error { return nil }
func (m *mockTaskRepo) Delete(id int) error { return nil }
func (m *mockTaskRepo) GetLogs() ([]domain.ActivityLog, error) { return nil, nil }
func (m *mockTaskRepo) GetDashboard() (map[string]int, error) { return nil, nil }


// 1. เคสทดสอบ: อัปเดตสถานะงานโดยเป็น "เจ้าของงาน"
func TestUpdateTaskStatus_Success(t *testing.T) {
	repo := newMockTaskRepo()
	service := NewTaskService(repo)

	// UserID 100 เป็นเจ้าของ Task 1 (ควรทำงานได้ไม่มี Error)
	err := service.UpdateTaskStatus(100, "userA", 1, "Completed")
	
	if err != nil {
		t.Errorf("Expected success, got error: %v", err)
	}

	task, _ := repo.GetByID(1)
	if task.Status != "Completed" {
		t.Errorf("Expected status to be Completed, got %s", task.Status)
	}
}

// 2. เคสทดสอบ: อัปเดตสถานะงานโดยที่ "ไม่ใช่เจ้าของงาน" (Unauthorized)
func TestUpdateTaskStatus_Unauthorized(t *testing.T) {
	repo := newMockTaskRepo()
	service := NewTaskService(repo)

	// UserID 200 ไม่ใช่เจ้าของ Task 1 (ควรจะเกิด Error)
	err := service.UpdateTaskStatus(200, "userB", 1, "Completed")
	
	if err == nil {
		t.Errorf("Expected unauthorized error, got success")
	}
	
	if err.Error() != "task not found or unauthorized" {
		t.Errorf("Expected error message 'task not found or unauthorized', got: %v", err.Error())
	}
}
