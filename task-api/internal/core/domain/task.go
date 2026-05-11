package domain

import "time"

type Task struct {
	ID        int       `db:"id" json:"id"`
	Title     string    `db:"title" json:"title"`
	Status    string    `db:"status" json:"status"`
	Description string    `db:"description" json:"description"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UserID    int       `db:"user_id" json:"user_id"`
}

type ActivityLog struct {
	ID        int       `db:"id" json:"id"`
	Action    string    `db:"action" json:"action"`
	Message   string    `db:"message" json:"message"`
	Timestamp time.Time `db:"timestamp" json:"timestamp"`
	UserID    int       `db:"user_id" json:"user_id"`
	Username  string    `db:"username" json:"username"`
	TaskTitle string    `db:"task_title" json:"task_title"`
	NewValue  string    `db:"new_value" json:"new_value"`
}