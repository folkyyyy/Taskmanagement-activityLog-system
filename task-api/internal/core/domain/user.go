package domain

type User struct {
	ID       int    `db:"id" json:"id"`
	Username string `db:"username" json:"username"`
	Password string `db:"password" json:"-"` // ใส่ "-" เพื่อไม่ให้คืนรหัสผ่านออกไปทาง JSON
}