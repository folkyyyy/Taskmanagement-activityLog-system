<script setup lang="ts">
import { useForm } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/zod'
import * as z from 'zod'

// รับค่าจากหน้าหลักว่าให้เปิด Modal หรือไม่
const props = defineProps<{ 
  isOpen: boolean,
  editTask?: { id: number, title: string, description: string } | null
}>()
// สร้าง Event สำหรับสั่งปิด Modal กลับไปที่หน้าหลัก
const emit = defineEmits(['close'])

const taskStore = useTaskStore()

// 1. สร้าง Schema สำหรับ Validation (บังคับกรอกชื่อ)
const schema = toTypedSchema(
  z.object({
    title: z.string().min(1, 'กรุณากรอกชื่องาน').max(50, 'ชื่องานต้องไม่เกิน 50 ตัวอักษร'), // ชื่อบังคับกรอก
    description: z.string().max(100, 'รายละเอียดต้องไม่เกิน 100 ตัวอักษร').optional().default(''), // คำอธิบายเว้นว่างได้
  })
)

const { errors, defineField, handleSubmit, isSubmitting, resetForm, setValues } = useForm({
  validationSchema: schema,
})

const [title, titleProps] = defineField('title')
const [description, descriptionProps] = defineField('description')

// เมื่อมีการส่งข้อมูลสำหรับแก้ไขมา ให้เอาไปใส่ใน Form
watch(() => props.editTask, (newTask) => {
  if (newTask) {
    setValues({
      title: newTask.title,
      description: newTask.description || ''
    })
  } else {
    resetForm()
  }
}, { immediate: true })

// 2. ฟังก์ชันเมื่อกดปุ่ม "บันทึก"
const onSubmit = handleSubmit(async (values) => {
  try {
    if (props.editTask) {
      // โหมดแก้ไข
      await taskStore.editTask(props.editTask.id, {
        title: values.title,
        description: values.description || ''
      })
    } else {
      // โหมดสร้างใหม่
      await taskStore.addTask({
        title: values.title,
        description: values.description || ''
      })
    }
    
    // เมื่อเสร็จแล้ว ล้างค่าใน Form และสั่งปิด Modal
    resetForm()
    emit('close')
  } catch (error) {
    alert(props.editTask ? 'เกิดข้อผิดพลาดในการแก้ไขงาน' : 'เกิดข้อผิดพลาดในการสร้างงาน')
  }
})

// ฟังก์ชันปิด Modal (พร้อมล้าง Form ป้องกันข้อมูลค้าง)
function closeModal() {
  resetForm()
  emit('close')
}
</script>

<template>
  <!-- แสดง Modal ก็ต่อเมื่อ isOpen = true -->
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-50 transition-opacity">
    <div class="bg-white rounded-xl shadow-xl w-full max-w-md p-6 relative">
      
      <!-- หัว Modal -->
      <div class="flex justify-between items-center mb-4">
        <h2 class="text-xl font-bold">{{ props.editTask ? 'แก้ไขงาน' : 'สร้างงานใหม่' }}</h2>
        <button @click="closeModal" class="text-gray-400 hover:text-gray-600">
          ✕
        </button>
      </div>

      <!-- ฟอร์มกรอกข้อมูล -->
      <form @submit="onSubmit" class="space-y-4">
        <div>
          <label class="block text-sm font-medium mb-1">ชื่องาน <span class="text-red-500">*</span></label>
          <input 
            v-model="title" 
            v-bind="titleProps"
            type="text" 
            class="w-full border rounded-lg p-2 outline-none focus:ring-2 focus:ring-blue-500"
            :class="{ 'border-red-500': errors.title }"
            placeholder="เช่น ทำระบบ Login"
          />
          <span class="text-red-500 text-xs mt-1 block">{{ errors.title }}</span>
        </div>

        <div>
          <label class="block text-sm font-medium mb-1">รายละเอียด</label>
          <textarea 
            v-model="description" 
            v-bind="descriptionProps"
            rows="3"
            class="w-full border rounded-lg p-2 outline-none focus:ring-2 focus:ring-blue-500"
            :class="{ 'border-red-500': errors.description }"
            placeholder="อธิบายรายละเอียดงานเพิ่มเติม (ไม่บังคับ)"
          ></textarea>
          <span class="text-red-500 text-xs mt-1 block">{{ errors.description }}</span>
        </div>

        <!-- ปุ่ม Action -->
        <div class="flex justify-end gap-2 mt-6">
          <button type="button" @click="closeModal" class="px-4 py-2 text-gray-600 bg-gray-100 rounded-lg hover:bg-gray-200">
            ยกเลิก
          </button>
          <button type="submit" :disabled="isSubmitting" class="px-4 py-2 text-white bg-blue-600 rounded-lg hover:bg-blue-700 disabled:bg-blue-300 flex items-center">
            <span v-if="isSubmitting" class="mr-2 animate-spin">⏳</span>
            บันทึก
          </button>
        </div>
      </form>

    </div>
  </div>
</template>