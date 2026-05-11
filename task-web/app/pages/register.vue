<script setup lang="ts">
definePageMeta({
  layout: false
})

import { useForm } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/zod'
import * as z from 'zod'
import { toast } from 'vue-sonner'

// 1. กำหนด Schema สำหรับตรวจสอบข้อมูล (Validation)
const schema = toTypedSchema(
  z.object({
    username: z.string().min(1, 'กรุณากรอกชื่อผู้ใช้'),
    password: z.string().min(4, 'รหัสผ่านต้องมีอย่างน้อย 4 ตัวอักษร'),
    confirmPassword: z.string().min(4, 'กรุณายืนยันรหัสผ่าน'),
  }).refine((data) => data.password === data.confirmPassword, {
    // กำหนดข้อความ Error เมื่อรหัสไม่ตรงกัน
    message: 'รหัสผ่านไม่ตรงกัน',
    // ระบุว่าให้เอาข้อความ Error นี้ไปแสดงที่ช่องไหน (ในที่นี้คือช่อง confirmPassword)
    path: ['confirmPassword'] 
  })
)

// 2. ตั้งค่า Form
const { errors, defineField, handleSubmit, isSubmitting } = useForm({
  validationSchema: schema,
})

// 3. เชื่อมต่อ Field กับตัวแปร (ทำ Validation ทันทีที่พิมพ์)
const [username, usernameProps] = defineField('username')
const [password, passwordProps] = defineField('password')
const [confirmPassword, confirmPasswordProps] = defineField('confirmPassword')

// 4. ฟังก์ชันส่งข้อมูลไปยัง Backend (Go)
const onSubmit = handleSubmit(async (values) => {
  try {
    const data = await useUserApi().RegisterUser(values)

    
    // ย้ายไปหน้าแรก
    toast.success('ลงทะเบียนสำเร็จ!')
    await navigateTo('/login')
  } catch (error: any) {
    const errorMsg = typeof error.data === 'string' ? error.data : error.data?.message;
    toast.error('ลงทะเบียนไม่สำเร็จ: ' + (errorMsg || 'ชื่อผู้ใช้หรือรหัสผ่านผิดพลาด'))
  }
})
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-100 p-4">
    <div class="max-w-md w-full bg-white rounded-xl shadow-lg p-8">
      <div class="text-center mb-8">
        <h1 class="text-3xl font-bold text-gray-800">Register</h1>
        <p class="text-gray-500 mt-2">สร้างบัญชีเพื่อจัดการงานของคุณ</p>
        <!-- ยังไม่มีบัญชี? -->
        <p class="text-sm text-gray-500 mt-4">
          มีบัญชีแล้ว? 
          <NuxtLink to="/login" class="text-blue-600 hover:underline">เข้าสู่ระบบ</NuxtLink>
        </p>
      </div>

      <form @submit="onSubmit" class="space-y-6">
        <!-- Username Field -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Username</label>
          <input
            v-model="username"
            v-bind="usernameProps"
            type="text"
            class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 outline-none transition"
            :class="{ 'border-red-500': errors.username }"
            placeholder="username"
          />
          <span class="text-red-500 text-xs mt-1 block">{{ errors.username }}</span>
        </div>

        <!-- Password Field -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Password</label>
          <input
            v-model="password"
            v-bind="passwordProps"
            type="password"
            class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 outline-none transition"
            :class="{ 'border-red-500': errors.password }"
            placeholder="••••••••"
          />
          <span class="text-red-500 text-xs mt-1 block">{{ errors.password }}</span>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Confirm Password</label>
          <input
            v-model="confirmPassword"
            v-bind="confirmPasswordProps"
            type="password"
            class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 outline-none transition"
            :class="{ 'border-red-500': errors.confirmPassword }"
            placeholder="••••••••"
          />
          <span class="text-red-500 text-xs mt-1 block">{{ errors.confirmPassword }}</span>
        </div>

        <!-- Submit Button -->
        <button
          type="submit"
          :disabled="isSubmitting"
          class="w-full bg-blue-600 hover:bg-blue-700 text-white font-semibold py-2 px-4 rounded-lg transition duration-200 disabled:bg-blue-300 flex justify-center items-center"
        >
          <span v-if="isSubmitting" class="animate-spin mr-2">🌀</span>
          {{ isSubmitting ? 'กำลังลงทะเบียน...' : 'Register' }}
        </button>
      </form>
    </div>
  </div>
</template>