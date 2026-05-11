
export interface Task {
  id: number
  title: string
  description: string
  status: 'Pending' | 'Completed'
  created_at?: string
  user_id?: number 
}

export interface Activity {
  id: number
  action: string
  message: string
  timestamp : string
  username: string
  new_value?: string
  task_title: string
}

// Type สำหรับตอนส่งข้อมูลไปสร้างงานใหม่ (ไม่จำเป็นต้องมี id หรือ status)
export interface CreateTaskPayload {
  title: string
  description: string
}

export interface DashboardData {
  total_tasks: number
  completed_tasks: number
  pending_tasks: number
}