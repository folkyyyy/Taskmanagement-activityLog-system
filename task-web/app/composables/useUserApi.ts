import type { LoginResponse, User, userLoginPayload } from '~/types/user'

export const useUserApi = () => {
  
  // สร้าง Instance หลักเพื่อไม่ให้โค้ดซ้ำซ้อน
  const api = $fetch.create({
    baseURL: 'http://localhost:8080/api',
  })

  // รวม API Endpoints ของ User ไว้ที่นี่ที่เดียว
  return {
    loginUser: (body: userLoginPayload) => api<LoginResponse>('/login', { method: 'POST', body }),
    RegisterUser: (body: userLoginPayload) => api<string>('/register', { method: 'POST', body }),
  }
}