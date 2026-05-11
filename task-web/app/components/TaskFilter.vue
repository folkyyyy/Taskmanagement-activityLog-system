<script setup lang="ts">
import { useDebounceFn } from '@vueuse/core'

const props = defineProps<{
  search: string
  status: string
}>()

const emit = defineEmits<{
  'update:search': [value: string]
  'update:status': [value: string]
}>()

// หน่วงเวลาการพิมพ์เพื่อไม่ให้ยิง API ถี่เกินไป (Debounce)
const updateSearch = useDebounceFn((e: Event) => {
  const target = e.target as HTMLInputElement
  emit('update:search', target.value)
}, 500)

const statuses = [
  { label: 'ทั้งหมด', value: '' },
  { label: 'กำลังทำ', value: 'Pending' },
  { label: 'เสร็จสิ้น', value: 'Completed' }
]

const setStatus = (val: string) => {
  emit('update:status', val)
}
</script>

<template>
  <div class="flex flex-col md:flex-row gap-4 mb-6">
    <!-- ค้นหาแบบ Text -->
    <div class="relative flex-1">
      <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
        <Icon name="ph:magnifying-glass" class="text-gray-400 text-lg" />
      </div>
      <input 
        type="text" 
        :value="search"
        @input="updateSearch"
        placeholder="ค้นหางาน..." 
        class="w-full pl-10 pr-4 py-2 border border-gray-200 bg-gray-50/50 rounded-xl focus:bg-white focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-all shadow-sm"
      >
    </div>
    
    <!-- กรองสถานะแบบ Segmented Control (Pills) -->
    <div class="flex bg-gray-100 p-1 rounded-xl shadow-sm md:w-auto w-full">
      <button 
        v-for="st in statuses" 
        :key="st.value"
        @click="setStatus(st.value)"
        type="button"
        :class="[
          'flex-1 md:flex-none px-4 py-1.5 text-sm font-medium rounded-lg transition-all duration-200',
          status === st.value 
            ? 'bg-white text-blue-600 shadow-sm ring-1 ring-black/5' 
            : 'text-gray-500 hover:text-gray-700 hover:bg-gray-200/50'
        ]"
      >
        {{ st.label }}
      </button>
    </div>
  </div>
</template>