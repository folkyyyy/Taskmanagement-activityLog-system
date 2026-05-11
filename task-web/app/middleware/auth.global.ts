export default defineNuxtRouteMiddleware((to) => {
  // ตรวจสอบว่ารันอยู่ที่ฝั่ง Client หรือ Server เพื่อความชัวร์
  const token = useCookie('auth_token')

  // ถ้าไม่มี Token และหน้าที่จะไปไม่ใช่หน้า Login หรือ Register
  if (!token.value && to.path !== '/login' && to.path !== '/register') {
    // ต้อง return เพื่อให้ Nuxt รู้ว่าต้องย้ายหน้าทันที
    return navigateTo('/login')
  }

  // ถ้ามี Token แล้วแต่อยากเข้าหน้า Login ให้กลับไปหน้าแรก
  if (token.value && to.path === '/login') {
    return navigateTo('/')
  }
})