package services

import (
	"errors"
	"task-api/internal/core/domain"
	"task-api/internal/core/ports"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	userRepo ports.UserRepository
}

// NewAuthService เป็นการสร้าง Service โดยรับ Repository ผ่าน Port
func NewAuthService(repo ports.UserRepository) ports.AuthService {
	return &authService{userRepo: repo}
}

func (s *authService) Register(username, password string) error {
	// 1. Hash รหัสผ่านก่อนบันทึก
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 2. สร้าง User Object
	user := &domain.User{
		Username: username,
		Password: string(hashedPassword),
	}

	// 3. สั่ง Repository บันทึก
	return s.userRepo.Create(user)
}

var jwtSecret = []byte("taskmanagementsecretkey") //สำหรับส่งแบบทดสอบ เดี๋ยวเราจะย้ายไปใช้ env  ในอนาคต

func (s *authService) Login(username, password string) (string, *domain.User, error) {
	// 1. ค้นหา User จาก Repository ด้วย Username
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return "", nil, errors.New("invalid username or password")
	}

	// 2. ตรวจสอบรหัสผ่านว่าตรงกับที่ Hash ไว้หรือไม่
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", nil, errors.New("invalid username or password")
	}

	// 3. สร้าง JWT Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(), // หมดอายุใน 24 ชั่วโมง
	})

	// 4. Sign Token ด้วย Secret Key
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", nil, err
	}

	return tokenString, user, nil
}