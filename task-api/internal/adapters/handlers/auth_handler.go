package handlers

import (
	"encoding/json"
	"net/http"
	"task-api/internal/core/ports"
)

type AuthHandler struct {
	authService ports.AuthService
}

// NewAuthHandler รับ AuthService เข้ามาใช้งาน
func NewAuthHandler(service ports.AuthService) *AuthHandler {
	return &AuthHandler{authService: service}
}

// RegisterHandler สำหรับรับ Request POST /register
func (h *AuthHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	// 1. ตรวจสอบ Method (Go เพียวต้องเช็คเอง)
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 2. รับ JSON เข้ามาแปลงเป็น Struct
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 3. สั่ง Service ให้ทำงาน (Business Logic)
	err := h.authService.Register(input.Username, input.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 4. ตอบกลับผลลัพธ์
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "สมัครสมาชิกสำเร็จ"})
}

func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	token, user, err := h.authService.Login(input.Username, input.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token, "username": user.Username})
}