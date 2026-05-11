import { defineStore } from 'pinia'
import { jwtDecode } from 'jwt-decode'

export const useAuthStore = defineStore('auth', () => {
  // 1. กำหนดสถานะของ Token
  // เราใช้ useCookie ของ Nuxt เพื่อให้ข้อมูล Sync ระหว่าง Browser และ Server อัตโนมัติ
  const token = useCookie<string | null>('auth_token', {
    maxAge: 60 * 60 * 24, // เก็บไว้ 1 วัน (หน่วยเป็นวินาที)
    sameSite: 'lax'
  })

  // 2. Getter: เช็คว่า Login อยู่หรือไม่
  const isAuthenticated = computed(() => !!token.value)

  // 2.1 Getter: ดึงข้อมูลผู้ใช้ปัจจุบันจาก Token
  const currentUser = computed(() => {
    if (!token.value) return null
    try {
      return jwtDecode<{ user_id: number; username: string }>(token.value)
    } catch (error) {
      console.error('Invalid token', error)
      return null
    }
  })

  // 3. Action: ฟังก์ชันสำหรับบันทึก Token เมื่อ Login สำเร็จ
  function setToken(newToken: string) {
    token.value = newToken
  }

  // 4. Action: ฟังก์ชันสำหรับ Logout
  function logout() {
    token.value = null
    // เมื่อ Logout ให้เด้งกลับไปหน้า Login ทันที
    navigateTo('/login')
  }

  return { 
    token, 
    isAuthenticated,
    currentUser,
    setToken, 
    logout 
  }
})