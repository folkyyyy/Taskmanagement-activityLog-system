<script setup lang="ts">
import type { Task } from '~/types/task'

const authStore = useAuthStore()
const taskStore = useTaskStore()
const isConfirmOpen = ref(false)
const taskToDelete = ref<number | null>(null)
const isModalOpen = ref(false)

const taskToEdit = ref<{ id: number, title: string, description: string } | null>(null)

function confirmDelete(id: number) {
  taskToDelete.value = id
  isConfirmOpen.value = true
}

function openCreateModal() {
  taskToEdit.value = null
  isModalOpen.value = true
}

function openEditModal(task: Task) {
  taskToEdit.value = {
    id: task.id,
    title: task.title,
    description: task.description
  }
  isModalOpen.value = true
}

// เมื่อกดยืนยันใน Dialog
async function executeDelete() {
  if (taskToDelete.value) {
    await taskStore.removeTask(taskToDelete.value)
    isConfirmOpen.value = false // ปิด Dialog
    taskToDelete.value = null // เคลียร์ ID
  }
}



const route = useRoute()
const router = useRouter()

// ดึงค่า query เริ่มต้นจาก URL
const filterSearch = ref(route.query.search as string || '')
const filterStatus = ref(route.query.status as string || '')

// เมื่อเปลี่ยน Filter ให้ไปอัปเดต URL
watch([filterSearch, filterStatus], ([newSearch, newStatus]) => {
  router.push({
    query: {
      ...route.query,
      search: newSearch || undefined,
      status: newStatus || undefined
    }
  })
})

// เมื่อ URL เปลี่ยน ให้ดึงข้อมูลจาก Backend ใหม่
watch(() => route.query, (newQuery) => {
  taskStore.fetchTasks({
    search: newQuery.search as string,
    status: newQuery.status as string
  })
}, { deep: true })

// เมื่อโหลดหน้านี้ขึ้นมา ให้ไปสั่งดึงข้อมูลจาก Backend ทันที (พร้อม Filter ปัจจุบัน)
onMounted(() => {
  taskStore.fetchTasks({
    search: filterSearch.value,
    status: filterStatus.value
  })
  taskStore.fetchActivities()
  taskStore.fetchDashboard()
})

// console.log(JSON.parse(JSON.stringify(taskStore.tasks)))
// console.log(JSON.parse(JSON.stringify(taskStore.activities)))


</script>

<template>
  <div class="min-h-screen bg-gray-50">

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      
      <!-- Dashboard Cards -->
      <DashboardCards 
        :total="taskStore.dashboard?.total_tasks ?? 0"
        :completed="taskStore.dashboard?.completed_tasks ?? 0"
        :pending="taskStore.dashboard?.pending_tasks ?? 0"
      />

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <!-- ฝั่งซ้าย: Task List (กินพื้นที่ 2 ส่วน) --> 
      <div class="lg:col-span-2 space-y-6">
        <div class="flex justify-between items-center">
          <h2 class="text-2xl font-semibold">All Tasks</h2>
          <button 
            @click="openCreateModal" 
            class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition flex items-center gap-1"
          >
            <Icon name="ph:plus-bold" /> New Task
          </button>
        </div>

        <div class="bg-white rounded-xl shadow-sm border p-4">
          <!-- Filter Components -->
          <TaskFilter 
            v-model:search="filterSearch"
            v-model:status="filterStatus"
          />

          <!-- แสดงรายการ Tasks (วนลูป) -->
          <div class="space-y-4">
            <div v-if="taskStore.tasks.length === 0" class="text-center text-gray-500 py-12 flex flex-col items-center gap-2">
              <Icon name="ph:empty" class="text-4xl text-gray-300" />
              <span>ไม่พบข้อมูลที่ค้นหา</span>
            </div>
            
            <TaskCard 
              v-for="task in taskStore.tasks" 
              :key="task.id" 
              :task="task" 
              @edit="openEditModal" 
              @delete="confirmDelete" 
            />
          </div>
        </div>
      </div>

      <!-- ฝั่งขวา: Timeline / Activities (กินพื้นที่ 1 ส่วน) -->
      <ActivityLog :activities="taskStore.activities" />
</div>
    </div>
    
    <TaskModal 
      :isOpen="isModalOpen" 
      :editTask="taskToEdit"
      @close="isModalOpen = false" 
    />
    <ConfirmDialog 
      :isOpen="isConfirmOpen"
      title="ยืนยันการลบงาน"
      message="คุณแน่ใจหรือไม่ว่าต้องการลบงานนี้? การกระทำนี้ไม่สามารถย้อนกลับได้"
      @cancel="isConfirmOpen = false"
      @confirm="executeDelete"
    />
    
  </div>
</template>