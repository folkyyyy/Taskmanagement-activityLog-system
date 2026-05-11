package main

import (
	"fmt"
	"net/http"
	"task-api/internal/adapters/handlers"
	middleware "task-api/internal/adapters/middlewares"
	"task-api/internal/adapters/repositories"
	"task-api/internal/core/services"

	"github.com/rs/cors"

	"github.com/go-chi/chi/v5"
)

func main() {
	repo := repositories.NewPostgresRepository()
	authService := services.NewAuthService(repo)
	taskService := services.NewTaskService(repo)

	authHandler := handlers.NewAuthHandler(authService)
	taskHandler := handlers.NewTaskHandler(taskService)

	r := chi.NewRouter()

	c := cors.New(cors.Options{
		// ยอมรับ Origin จาก Nuxt.js (ปกติคือ localhost:3000)
		AllowedOrigins: []string{"http://localhost:3000"},
		// ยอมรับ Method ที่เราใช้งาน
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		// ยอมรับ Header ที่จำเป็น (สำคัญมากสำหรับ JWT)
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // แคชผลลัพธ์ของ Preflight request ไว้ 5 นาที
	})

	handler := c.Handler(r)

	r.Route("/api", func(r chi.Router) {
		// Public Routes (ไม่ต้องใช้ Token)
		r.Post("/register", authHandler.RegisterHandler)
		r.Post("/login", authHandler.LoginHandler)

		// Protected Routes (ต้องใช้ Token)
		r.Group(func(r chi.Router) {
			r.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(middleware.AuthMiddleware(next.ServeHTTP))
			})

			r.Get("/activities", taskHandler.GetActivitiesHandler)
			r.Get("/dashboard", taskHandler.GetDashboardHandler)

			r.Route("/tasks", func(r chi.Router) {
				r.Get("/", taskHandler.GetTasksHandler)
				r.Post("/", taskHandler.CreateTaskHandler)

				r.Route("/{id}", func(r chi.Router) {
					r.Put("/", taskHandler.UpdateTaskHandler)           // สำหรับแก้ไข Title / Description
					r.Patch("/status", taskHandler.UpdateStatusHandler) // สำหรับอัพเดต Status อย่างเดียว
					r.Delete("/", taskHandler.DeleteTaskHandler)
				})
			})
		})
	})

	fmt.Println("Server is running on port 8080...")
	http.ListenAndServe(":8080", handler)
}
