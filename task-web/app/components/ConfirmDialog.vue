<script setup lang="ts">
// รับค่าเพื่อกำหนดการเปิด/ปิด, หัวข้อ และข้อความ
defineProps<{
  isOpen: boolean
  title: string
  message: string
}>()

// ประกาศ Event ที่จะส่งกลับไปหน้าหลัก
const emit = defineEmits(['confirm', 'cancel'])
</script>

<template>
  <div v-if="isOpen" class="fixed inset-0 z-[100] flex items-center justify-center bg-black/40 backdrop-blur-sm transition-all duration-300">
    <div class="bg-white rounded-2xl shadow-xl w-full max-w-sm p-6 transform transition-all scale-100 opacity-100">
      
      <!-- ไอคอนและข้อความ -->
      <div class="flex flex-col items-center text-center">
        <div class="w-12 h-12 rounded-full bg-red-100 flex items-center justify-center mb-4 text-red-600">
          <Icon name="ph:warning-circle-fill" class="text-3xl" />
        </div>
        <h3 class="text-xl font-bold text-gray-900 mb-2">{{ title }}</h3>
        <p class="text-gray-500 text-sm">{{ message }}</p>
      </div>

      <!-- ปุ่มกด -->
      <div class="flex gap-3 mt-6">
        <button 
          @click="emit('cancel')" 
          class="flex-1 px-4 py-2 bg-gray-100 text-gray-700 font-medium rounded-lg hover:bg-gray-200 transition"
        >
          ยกเลิก
        </button>
        <button 
          @click="emit('confirm')" 
          class="flex-1 px-4 py-2 bg-red-600 text-white font-medium rounded-lg hover:bg-red-700 transition"
        >
          ลบข้อมูล
        </button>
      </div>

    </div>
  </div>
</template>