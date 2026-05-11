<script setup lang="ts">
import type { Task } from '~/types/task'

const props = defineProps<{
  task: Task
}>()

const authStore = useAuthStore()
const taskStore = useTaskStore()

const emit = defineEmits<{
  (e: 'edit', task: Task): void
  (e: 'delete', id: number): void
}>()
</script>

<template>
  <div class="p-4 border rounded-xl flex justify-between items-center group hover:border-blue-300 transition bg-white">
    <!-- ฝั่งซ้าย: ข้อมูลงาน -->
    <div class="flex items-start gap-4">
      
      <!-- ไอคอนตกแต่ง (แทนที่ปุ่มกดเดิม) -->
      <div class="mt-1 flex-shrink-0 text-2xl text-gray-300">
        <Icon name="ph:clipboard-text" />
      </div>

      <!-- ชื่อและรายละเอียดงาน -->
      <div>
        <h3 
          class="font-medium text-lg transition-all duration-300 flex items-center gap-2"
          :class="task.status === 'Completed' ? 'text-gray-400 line-through' : 'text-gray-800'"
        >
          {{ task.title }}
          <span v-if="task.user_id === authStore.currentUser?.user_id" class="text-[10px] bg-blue-100 text-blue-700 px-2 py-0.5 rounded-full leading-tight font-normal">
            งานของคุณ
          </span>
        </h3>
        <p class="text-gray-500 text-sm mt-1">{{ task.description }}</p>
      </div>
    </div>
    
    <!-- ฝั่งขวา: Status Badge และปุ่มจัดการ -->
    <div class="flex items-center gap-3">
      <!-- Status Badge  -->
      <button 
        :disabled="task.user_id !== authStore.currentUser?.user_id"
        @click="taskStore.toggleTaskStatus(task.id, task.status)"
        class="w-24 justify-center px-3 py-1.5 text-xs font-semibold rounded-full transition-all border flex items-center gap-1.5"
        :class="[
          task.status === 'Completed' 
            ? 'bg-green-50 text-green-600 border-green-200' 
            : 'bg-yellow-50 text-yellow-600 border-yellow-200',
          task.user_id === authStore.currentUser?.user_id ? 'hover:shadow-sm cursor-pointer hover:opacity-80' : 'cursor-default'
        ]"
      >
        <Icon :name="task.status === 'Completed' ? 'ph:check-circle-fill' : 'ph:clock-fill'" class="text-sm shrink-0" />
        <span>{{ task.status === 'Completed' ? 'เสร็จสิ้น' : 'กำลังทำ' }}</span>
      </button>

      <!-- กลุ่มปุ่มลบ/แก้ไข (สงวนพื้นที่ไว้ 72px เพื่อให้ Badge ตรงกันเสมอ) -->
      <div class="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity w-[72px] justify-end"> 
        <template v-if="task.user_id === authStore.currentUser?.user_id">
          <button 
            @click="emit('edit', task)"
            class="text-gray-400 hover:text-yellow-600 p-1.5 rounded-lg hover:bg-yellow-50 transition-colors"
            title="แก้ไขงาน"
          >
            <Icon name="ph:pencil" class="text-xl" />
          </button>
          <button 
            @click="emit('delete', task.id)"
            class="text-gray-400 hover:text-red-600 p-1.5 rounded-lg hover:bg-red-50 transition-colors"
            title="ลบงาน"
          >
            <Icon name="ph:trash" class="text-xl" />
          </button>
        </template>
      </div>
    </div>
  </div>
</template>
