<script setup lang="ts">
import type { Activity } from '~/types/task'

const props = defineProps<{
  activities: Activity[]
}>()
</script>

<template>
  <div class="bg-white rounded-xl shadow-sm border p-6 h-fit">
    <h2 class="text-xl font-semibold mb-6">Recent Activities</h2>
    
    <div class="max-h-[500px] overflow-y-auto pr-4 -mr-2 custom-scrollbar">
      <div class="space-y-6 border-l-2 border-gray-100 pl-4 ml-2">
        <div v-if="activities.length === 0" class="text-gray-500 text-sm">
          ยังไม่มีความเคลื่อนไหว
        </div>

        <div 
          v-for="log in activities" 
          :key="log.id" 
          class="relative"
        >
          <!-- จุดกลมๆ บน Timeline -->
          <div class="absolute -left-[21px] top-1 w-3 h-3 rounded-full ring-4 ring-white" :class="getActionColor(log.action)"></div>

          <p class="text-sm font-medium text-gray-800" :title="log.task_title">
            {{log.username}} {{ log.message }}
            <span class="text-gray-400">"{{ log.task_title?.length > 25 ? log.task_title.substring(0, 25) + '...' : log.task_title }}"</span>
            <span v-if="log.action === 'UPDATE_STATUS' && log.new_value" class="text-blue-600 font-semibold">
              เป็น {{ log.new_value == "Completed" ? 'เสร็จสิ้น' : 'กำลังทำ' }}
            </span>
          </p>
          <p class="text-xs text-gray-400 mt-1"><TimeAgo :time="log.timestamp" /></p>
        </div>
      </div>
    </div>
  </div>
</template>
