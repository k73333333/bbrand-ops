<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { NCard, NButton, NForm, NFormItem, NInput, useMessage, NIcon, NSpace } from 'naive-ui'
import { Person, Mail, Phone, Home, LogOut, ArrowBack } from '@vicons/ionicons5'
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
  <div class="min-h-screen bg-gray-50 pb-20">
    <header class="bg-blue-500 text-white px-4 py-3">
      <div class="flex items-center justify-between">
        <NButton text class="text-white" @click="router.push('/')">
          <NIcon :component="ArrowBack" />
        </NButton>
        <span class="text-lg font-bold">个人中心</span>
        <NButton text class="text-white" @click="handleLogout">
          <NIcon :component="LogOut" />
        </NButton>
      </div>
    </header>
    
    <div class="px-4 py-4">
      <NCard class="p-4">
        <div class="flex items-center mb-4">
          <div class="w-16 h-16 rounded-full bg-blue-100 flex items-center justify-center">
            <NIcon :component="Person" class="text-blue-500" :size="32" />
          </div>
          <div class="ml-3">
            <h3 class="font-bold text-lg">{{ userInfo.username }}</h3>
            <p class="text-gray-500 text-sm">{{ userInfo.role_name }}</p>
          </div>
        </div>
        
        <NButton v-if="!editing" type="primary" block @click="handleEdit">
          编辑资料
        </NButton>
        <NSpace v-else class="w-full justify-between">
          <NButton type="primary" @click="handleSave">保存</NButton>
          <NButton @click="editing = false">取消</NButton>
        </NSpace>
      </NCard>
      
      <NCard class="p-4 mt-4">
        <NForm>
          <NFormItem label="用户名">
            <NInput v-model:value="userInfo.username" :disabled="!editing" />
          </NFormItem>
          <NFormItem label="邮箱">
            <NInput v-model:value="userInfo.email" :disabled="!editing" :prefix-icon="Mail" />
          </NFormItem>
          <NFormItem label="手机号">
            <NInput v-model:value="userInfo.phone" :disabled="!editing" :prefix-icon="Phone" />
          </NFormItem>
          <NFormItem label="注册时间">
            <NInput v-model:value="userInfo.created_at" disabled />
          </NFormItem>
        </NForm>
      </NCard>
    </div>
  </div>
</template>
