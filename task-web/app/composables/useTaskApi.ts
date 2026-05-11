import type { Task, Activity, CreateTaskPayload, DashboardData } from '~/types/task'

export const useTaskApi = () => {
  const authStore = useAuthStore()
  
  // สร้าง Instance หลักเพื่อไม่ให้โค้ดซ้ำซ้อน
  const api = $fetch.create({
    baseURL: 'http://localhost:8080/api',
    onRequest({ options }) {
      if (authStore.token) {
        options.headers = new Headers(options.headers)
        options.headers.set('Authorization', `Bearer ${authStore.token}`)
      }
    }
  })

  // รวม API Endpoints ของ Task ไว้ที่นี่ที่เดียว
  return {
    getTasks: (query?: { search?: string, status?: string }) => api<Task[]>('/tasks', { method: 'GET', query }),
    getActivities: () => api<Activity[]>('/activities', { method: 'GET' }),
    getDashboard: () => api<DashboardData>('/dashboard', { method: 'GET' }),
    createTask: (body: CreateTaskPayload) => api<Task>('/tasks', { method: 'POST', body }),
    editTask: (id: number, body: CreateTaskPayload) => api<Task>(`/tasks/${id}`, { method: 'PUT', body }),
    updateTaskStatus: (id: number, status: string) => api<Task>(`/tasks/${id}/status`, { method: 'PATCH', body: { status } }),
    deleteTask: (id: number) => api(`/tasks/${id}`, { method: 'DELETE' })
  }
}