<script setup lang="ts">
import { useTimeAgo } from '@vueuse/core'

const props = defineProps<{
  time: string | Date | number
}>()

// useTimeAgo จะอัปเดตแบบเรียลไทม์ และเราต้องการให้มันใช้ภาษาไทยเพื่อให้เหมือนเดิม
const timeAgo = useTimeAgo(() => props.time, {
  messages: {
    justNow: 'เมื่อสักครู่นี้',
    past: (n: string) => (n.match(/\d/) ? `${n}ที่แล้ว` : n),
    future: (n: string) => `ในอีก ${n}`,
    month: (n: number, past: boolean) => n === 1 ? (past ? 'เดือนที่แล้ว' : 'เดือนหน้า') : `${n} เดือน`,
    year: (n: number, past: boolean) => n === 1 ? (past ? 'ปีที่แล้ว' : 'ปีหน้า') : `${n} ปี`,
    day: (n: number, past: boolean) => n === 1 ? (past ? 'เมื่อวาน' : 'พรุ่งนี้') : `${n} วัน`,
    week: (n: number, past: boolean) => n === 1 ? (past ? 'สัปดาห์ที่แล้ว' : 'สัปดาห์หน้า') : `${n} สัปดาห์`,
    hour: (n: number, past: boolean) => `${n} ชั่วโมง`,
    minute: (n: number, past: boolean) => `${n} นาที`,
    second: (n: number, past: boolean) => `${n} วินาที`,
  } as any
})
</script>

<template>
  <span>{{ timeAgo }}</span>
</template>
