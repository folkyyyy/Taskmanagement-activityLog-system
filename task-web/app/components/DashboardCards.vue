<script setup lang="ts">
const props = defineProps<{
  total: number
  completed: number
  pending: number
}>()
</script>

<template>
  <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
    
    <!-- Total Tasks Card -->
    <div class="bg-white rounded-xl shadow-sm border border-gray-100 p-6 flex items-center gap-4 transition-transform hover:-translate-y-1">
      <div class="w-14 h-14 rounded-full bg-blue-50 flex items-center justify-center flex-shrink-0">
        <Icon name="ph:list-checks-bold" class="text-2xl text-blue-600" />
      </div>
      <div>
        <p class="text-sm font-medium text-gray-500">งานทั้งหมด</p>
        <p class="text-3xl font-bold text-gray-800">{{ total || 0 }}</p>
      </div>
    </div>

    <!-- Completed Tasks Card -->
    <div class="bg-white rounded-xl shadow-sm border border-gray-100 p-6 flex items-center gap-4 transition-transform hover:-translate-y-1">
      <div class="w-14 h-14 rounded-full bg-green-50 flex items-center justify-center flex-shrink-0">
        <Icon name="ph:check-circle-bold" class="text-2xl text-green-600" />
      </div>
      <div>
        <p class="text-sm font-medium text-gray-500">เสร็จสิ้นแล้ว</p>
        <p class="text-3xl font-bold text-gray-800">{{ completed || 0 }}</p>
      </div>
    </div>

    <!-- Pending Tasks Card -->
    <div class="bg-white rounded-xl shadow-sm border border-gray-100 p-6 flex items-center gap-4 transition-transform hover:-translate-y-1">
      <div class="w-14 h-14 rounded-full bg-yellow-50 flex items-center justify-center flex-shrink-0">
        <Icon name="ph:clock-bold" class="text-2xl text-yellow-600" />
      </div>
      <div>
        <p class="text-sm font-medium text-gray-500">รอดำเนินการ</p>
        <p class="text-3xl font-bold text-gray-800">{{ pending || 0 }}</p>
      </div>
    </div>

  </div>
</template>