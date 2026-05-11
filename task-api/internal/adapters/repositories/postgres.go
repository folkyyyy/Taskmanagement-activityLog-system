package repositories

import (
	"fmt"
	"log"
	"os"
	"task-api/internal/core/domain"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type PostgresRepository struct {
	db *sqlx.DB
}

func NewPostgresRepository() *PostgresRepository {
	// ดึงค่าจาก Docker Environment
	host := os.Getenv("DB_HOST")
    user := os.Getenv("DB_USER")
    pass := os.Getenv("DB_PASSWORD")
    name := os.Getenv("DB_NAME")
    port := os.Getenv("DB_PORT")


	//กรณีถ้ารันข้างนอก Docker
	if host == "" { host = "localhost" }
    if user == "" { user = "user" }
    if pass == "" { pass = "password" }
    if name == "" { name = "taskdb" }
    if port == "" { port = "5555" }

	// รวมร่าง DSN พร้อมใส่ timezone เพื่อให้ Query เวลาออกมาตรง
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable timezone=Asia/Bangkok",
		host, user, pass, name, port)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		// ถ้าต่อไม่ได้ ให้ Log บอกด้วยว่าพยายามต่อไปที่ไหน (แต่อย่าโชว์ Password ใน Log จริงนะ)
		log.Fatalf("❌ Connect DB Failed [%s:%s]: %v", host, port, err)
	}

	fmt.Println("✅ Database connected successfully")

	// สร้าง Table เริ่มต้น
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY,
		user_id INTEGER REFERENCES users(id),
		title TEXT NOT NULL,
		description TEXT,
		status TEXT DEFAULT 'Pending',
		created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS activity_logs (
		id SERIAL PRIMARY KEY,
		user_id INTEGER REFERENCES users(id),
		action TEXT NOT NULL,
		message TEXT NOT NULL,
		timestamp TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
		username TEXT,
		task_title TEXT,
		new_value TEXT
	);`
	db.MustExec(schema)

	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(user *domain.User) error {
	// เขียน SQL Insert ตรงๆ
	// ใช้ $1, $2 เพื่อป้องกัน SQL Injection (Security Best Practice)
	query := `INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id`

	// รันคำสั่ง SQL และรับ ID กลับมาใส่ใน struct user
	err := r.db.QueryRow(query, user.Username, user.Password).Scan(&user.ID)
	if err != nil {
		return fmt.Errorf("could not create user: %v", err)
	}

	return nil
}

func (r *PostgresRepository) GetByUsername(username string) (*domain.User, error) {
	var user domain.User
	query := `SELECT id, username, password FROM users WHERE username = $1`

	// ใช้ Get ของ sqlx เพื่อดึงข้อมูล 1 แถวมาใส่ใน struct
	err := r.db.Get(&user, query, username)
	if err != nil {
		return nil, fmt.Errorf("user not found: %v", err)
	}

	return &user, nil
}

func (r *PostgresRepository) CreateTask(task *domain.Task) error {
	query := `INSERT INTO tasks (user_id, title, description, status) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, task.UserID, task.Title, task.Description, task.Status)
	return err
}

func (r *PostgresRepository) SaveLog(log *domain.ActivityLog) error {
	query := `INSERT INTO activity_logs (user_id, username, task_title, action, message, new_value) 
              VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.Exec(query,
		log.UserID,
		log.Username,
		log.TaskTitle,
		log.Action,
		log.Message,
		log.NewValue,
	)
	return err
}

func (r *PostgresRepository) GetAll(search string, status string) ([]domain.Task, error) {
	var tasks []domain.Task
	
	// 1. เริ่มต้น Query พื้นฐาน
	query := `SELECT id, user_id, title, description, status, created_at FROM tasks WHERE 1=1`
	args := []interface{}{}
	placeholderNum := 1

	// 2. ถ้ามีการส่ง Search มา (ค้นหาจาก Title แบบไม่สนตัวพิมพ์เล็ก-ใหญ่)
	if search != "" {
		query += fmt.Sprintf(" AND title ILIKE $%d", placeholderNum)
		args = append(args, "%"+search+"%")
		placeholderNum++
	}

	// 3. ถ้ามีการส่ง Status มา (เช่น Completed หรือ Pending)
	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", placeholderNum)
		args = append(args, status)
		placeholderNum++
	}

	// 4. เรียงลำดับตามเวลาล่าสุด
	query += " ORDER BY created_at DESC"

	// 5. รัน SQL ด้วย sqlx
	err := r.db.Select(&tasks, query, args...)
	return tasks, err
}

func (r *PostgresRepository) GetByID(id int) (*domain.Task, error) {
	var task domain.Task
	query := `SELECT id, user_id, title, description, status FROM tasks WHERE id = $1`
	err := r.db.Get(&task, query, id)
	return &task, err
}

func (r *PostgresRepository) UpdateStatus(task *domain.Task) error {
	query := `UPDATE tasks SET status = $1 WHERE id = $2`
	_, err := r.db.Exec(query, task.Status, task.ID)
	return err
}

func (r *PostgresRepository) EditTask(task *domain.Task) error {
	query := `UPDATE tasks SET title = $1, description = $2 WHERE id = $3`
	_, err := r.db.Exec(query, task.Title, task.Description, task.ID)
	return err
}

func (r *PostgresRepository) Delete(id int) error {
	query := `DELETE FROM tasks WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *PostgresRepository) GetLogs() ([]domain.ActivityLog, error) {
	var logs []domain.ActivityLog
	// ดึง Log โดยเรียงจากล่าสุดขึ้นก่อน และจำกัดจำนวน (เช่น 20 รายการล่าสุด)
	query := `SELECT id, user_id, username, task_title, action, message, new_value, timestamp 
              FROM activity_logs 
              ORDER BY timestamp DESC LIMIT 20`
	
	err := r.db.Select(&logs, query)
	return logs, err
}

func (r *PostgresRepository) GetDashboard() (map[string]int, error) {
	var totalTasks int
	var completedTasks int
	var pendingTasks int
	// Query เดียวดึงข้อมูลทั้งหมดมาเลย
	query := `SELECT 
				(SELECT COUNT(*) FROM tasks) AS total_tasks,
				(SELECT COUNT(*) FROM tasks WHERE status = 'Completed') AS completed_tasks,
				(SELECT COUNT(*) FROM tasks WHERE status = 'Pending') AS pending_tasks`
	err := r.db.QueryRow(query).Scan(&totalTasks, &completedTasks, &pendingTasks)
	if err != nil {
		return nil, fmt.Errorf("could not get dashboard data: %v", err)
	}

	return map[string]int{
		"total_tasks":     totalTasks,
		"completed_tasks": completedTasks,
		"pending_tasks":   pendingTasks,
	}, nil
}
