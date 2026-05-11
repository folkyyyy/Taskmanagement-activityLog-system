package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"task-api/internal/core/ports"

	"github.com/go-chi/chi/v5"
)

type TaskHandler struct {
    taskService ports.TaskService
}

func NewTaskHandler(service ports.TaskService) *TaskHandler {
    return &TaskHandler{taskService: service}
}

func (h *TaskHandler) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    // ดึง user_id จาก Context (ที่ Middleware ฝากไว้)
    userID, _ := r.Context().Value("user_id").(int)
    username, _ := r.Context().Value("username").(string)

    var input struct {
        Title       string `json:"title"`
        Description string `json:"description"`
    }

    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "Invalid input", http.StatusBadRequest)
        return
    }

    // ส่ง userID และ username เข้าไปพร้อมกับข้อมูล Task
    err := h.taskService.CreateTask(userID, username, input.Title, input.Description)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]string{"message": "สร้าง Task สำเร็จ"})
}

// GET /tasks
func (h *TaskHandler) GetTasksHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }
    // ดึงค่าจาก URL เช่น /tasks?search=งาน&status=Done
	search := r.URL.Query().Get("search")
	status := r.URL.Query().Get("status")
    tasks, err := h.taskService.GetTasks(search, status)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(tasks)
}

// Patch /tasks/{id}/status
func (h *TaskHandler) UpdateStatusHandler(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    taskID, _ := strconv.Atoi(idStr)
    userID, _ := r.Context().Value("user_id").(int)
    username, _ := r.Context().Value("username").(string)

    var input struct {
        Status string `json:"status"`
    }
    json.NewDecoder(r.Body).Decode(&input)

    err := h.taskService.UpdateTaskStatus(userID, username, taskID, input.Status)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"message": "เปลี่ยนสถานะ Task สำเร็จ"})
}

// PUT /tasks/{id}
func (h *TaskHandler) UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    taskID, _ := strconv.Atoi(idStr)
    userID, _ := r.Context().Value("user_id").(int)
    username, _ := r.Context().Value("username").(string)

    var input struct {
        Title       string `json:"title"`
        Description string `json:"description"`
    }
    json.NewDecoder(r.Body).Decode(&input)

    err := h.taskService.EditTask(userID, username, taskID, input.Title, input.Description)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"message": "แก้ไข Task สำเร็จ"})
}

// DELETE /tasks/{id}
func (h *TaskHandler) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	taskID, _ := strconv.Atoi(idStr)
	userID, _ := r.Context().Value("user_id").(int)
	username, _ := r.Context().Value("username").(string)

	err := h.taskService.DeleteTask(userID, username, taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "ลบ Task สำเร็จ"})
}

func (h *TaskHandler) GetActivitiesHandler(w http.ResponseWriter, r *http.Request) {

	logs, err := h.taskService.GetRecentActivities()
	if err != nil {
		http.Error(w, "Failed to fetch activities", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

func (h *TaskHandler) GetDashboardHandler(w http.ResponseWriter, r *http.Request) {
    dashboardData, err := h.taskService.GetDashboard()
    if err != nil {
        http.Error(w, "Failed to fetch dashboard data", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(dashboardData)
}