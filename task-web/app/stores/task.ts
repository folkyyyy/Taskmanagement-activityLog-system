import { defineStore } from 'pinia'
import { toast } from 'vue-sonner'
import {type DashboardData, type Activity, type CreateTaskPayload, type Task } from '~/types/task'

export const useTaskStore = defineStore('task', () => {
  // 1. ตัวแปรเก็บข้อมูล
  const tasks = ref<Task[]>([])
  const activities = ref<Activity[]>([])
  const dashboard = ref<DashboardData | null>(null)
  
  const taskApi = useTaskApi()

  const currentQuery = ref({ search: '', status: '' })

  // 2. ฟังก์ชันดึงรายการ Tasks
  async function fetchTasks(query?: { search?: string, status?: string }) {
    try {
      if (query) {
        currentQuery.value = { search: query.search || '', status: query.status || '' }
      }
      const data = await taskApi.getTasks(currentQuery.value)
      tasks.value = data || [] 
    } catch (error) {
      console.error('ไม่สามารถดึงข้อมูล Tasks ได้:', error)
      toast.error('ไม่สามารถดึงข้อมูล Tasks ได้')
    }
  }

  // 3. ฟังก์ชันดึงรายการ Activities (Timeline)
  async function fetchActivities() {
    try {
      const data = await taskApi.getActivities()
      activities.value = data || []
    } catch (error) {
      console.error('ไม่สามารถดึงข้อมูล Activities ได้:', error)
      toast.error('ไม่สามารถดึงข้อมูล Activities ได้')
    }
  }

  async function fetchDashboard() {
    try {
      const data = await taskApi.getDashboard()
      if (data) {
        dashboard.value = data || null
      }
    } catch (error) {
      console.error('ไม่สามารถดึงข้อมูล Dashboard ได้:', error)
      dashboard.value = null
    }
  }

  async function addTask(payload: CreateTaskPayload) {
    try {
      await taskApi.createTask(payload)
      
      // เมื่อสร้างเสร็จ ให้ไปดึงข้อมูล Tasks และ Activities ล่าสุดมาแสดงผลทันที
      // วิธีนี้ข้อมูลจะ Sync กับ Database แบบ 100%
      await fetchTasks()
      await fetchActivities()
      await fetchDashboard()
      toast.success('สร้างงานสำเร็จ!')
    } catch (error) {
      console.error('สร้างงานไม่สำเร็จ:', error)
      toast.error('สร้างงานไม่สำเร็จ!')
      throw error // โยน Error ออกไปให้ UI จัดการต่อ
    }
  }

  async function editTask(id: number, payload: CreateTaskPayload) {
    try {
      await taskApi.editTask(id, payload)
      await fetchTasks()
      await fetchActivities()
      await fetchDashboard()
      toast.success('แก้ไขงานสำเร็จ!')
    } catch (error: any) {
      console.error('แก้ไขงานไม่สำเร็จ:', error)
      const msg = error.data?.message || error.message || 'คุณไม่มีสิทธิ์แก้ไขงานนี้'
      toast.error('แก้ไขงานไม่สำเร็จ: ' + msg)
      throw error
    }
  }

  async function toggleTaskStatus(id: number, currentStatus: string) {
    try {
      // ถ้าปัจจุบันเป็น Pending ให้เปลี่ยนเป็น Completed ถ้าเป็น Completed ให้กลับเป็น Pending
      const newStatus = currentStatus === 'Pending' ? 'Completed' : 'Pending'
      
      await taskApi.updateTaskStatus(id, newStatus)
      
      // อัปเดตข้อมูลบนหน้าจอทันที
      await fetchTasks()
      await fetchActivities()
      await fetchDashboard()
      toast.success('เปลี่ยนสถานะงานสำเร็จ!')
    } catch (error: any) {
      console.error('เปลี่ยนสถานะไม่สำเร็จ:', error)
      const msg = error.data?.message || error.message || 'คุณไม่มีสิทธิ์เปลี่ยนสถานะงานนี้'
      toast.error('เปลี่ยนสถานะไม่สำเร็จ: ' + msg)
    }
  }

  async function removeTask(id: number) {
    try {
      await taskApi.deleteTask(id)
      
      // ดึงข้อมูลใหม่เพื่อรีเฟรชหน้าจอ
      await fetchTasks()
      await fetchActivities()
      await fetchDashboard()
      toast.success('ลบงานสำเร็จ!')
    } catch (error: any) {
      console.error('ลบงานไม่สำเร็จ:', error)
      const msg = error.data?.message || error.message || 'คุณไม่มีสิทธิ์ลบงานนี้'
      toast.error('ลบงานไม่สำเร็จ: ' + msg)
    }
  }

  return { 
    tasks, 
    activities, 
    dashboard,
    fetchTasks, 
    fetchActivities,
    fetchDashboard,
    addTask,
    editTask,
    toggleTaskStatus,
    removeTask
  }
})