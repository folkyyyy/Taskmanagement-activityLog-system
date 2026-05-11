<script setup lang="ts">
const authStore = useAuthStore()
</script>

<template>
  <div>
    <nav class="bg-white shadow px-6 py-4 flex justify-between items-center">
      <h1 class="text-xl font-bold text-gray-800">Task Manager</h1>
      <button 
        @click="authStore.logout()" 
        class="text-red-500 hover:text-red-700 font-medium transition"
      >
        ออกจากระบบ
      </button>
    </nav>
    <main>
      <slot />
    </main>
  </div>
</template>