<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { NCard, NButton, NForm, NFormItem, NInput, useMessage, NIcon, NSpace } from 'naive-ui'
import { Person, Mail, Phone, Home, LogOut } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { userApi } from '@shared/api'
import { useStore } from '@shared/store'

const router = useRouter()
const message = useMessage()
const { clearUser, state } = useStore()

const userInfo = ref({
  username: '',
  email: '',
  phone: '',
  role_name: '',
  created_at: ''
})

const editing = ref(false)

const handleEdit = () => {
  editing.value = true
}

const handleSave = () => {
  editing.value = false
  message.success('信息已更新')
}

const handleLogout = () => {
  clearUser()
  message.success('退出成功')
  router.push('/')
}

onMounted(() => {
  userApi.list(1, 1).then((res) => {
    if (res.code === 200 && res.data.list.length > 0) {
      userInfo.value = res.data.list[0]
    }
  })
})
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <nav class="bg-white shadow-sm sticky top-0 z-50">
      <div class="max-w-6xl mx-auto px-6 h-16 flex items-center justify-between">
        <div class="flex items-center">
          <NIcon :component="Home" class="text-blue-500" :size="28" />
          <span class="text-xl font-bold text-gray-800 ml-2">BBrand</span>
        </div>
        <NButton text @click="handleLogout">
          <NIcon :component="LogOut" />
          退出
        </NButton>
      </div>
    </nav>
    
    <div class="max-w-2xl mx-auto px-6 py-8">
      <NCard class="p-6">
        <div class="flex items-center justify-between mb-6">
          <h2 class="text-xl font-bold text-gray-800">个人中心</h2>
          <NButton v-if="!editing" type="primary" @click="handleEdit">
            编辑资料
          </NButton>
          <NSpace v-else>
            <NButton type="primary" @click="handleSave">保存</NButton>
            <NButton @click="editing = false">取消</NButton>
          </NSpace>
        </div>
        
        <div class="flex items-center mb-6">
          <div class="w-20 h-20 rounded-full bg-blue-100 flex items-center justify-center">
            <NIcon :component="Person" class="text-blue-500" :size="40" />
          </div>
          <div class="ml-4">
            <h3 class="text-xl font-semibold">{{ userInfo.username }}</h3>
            <p class="text-gray-500">{{ userInfo.role_name }}</p>
          </div>
        </div>
        
        <NForm :model="userInfo">
          <NFormItem label="用户名" path="username">
            <NInput v-model:value="userInfo.username" :disabled="!editing" />
          </NFormItem>
          <NFormItem label="邮箱" path="email">
            <NInput v-model:value="userInfo.email" :disabled="!editing" :prefix-icon="Mail" />
          </NFormItem>
          <NFormItem label="手机号" path="phone">
            <NInput v-model:value="userInfo.phone" :disabled="!editing" :prefix-icon="Phone" />
          </NFormItem>
          <NFormItem label="注册时间" path="created_at">
            <NInput v-model:value="userInfo.created_at" disabled />
          </NFormItem>
        </NForm>
      </NCard>
    </div>
  </div>
</template>
