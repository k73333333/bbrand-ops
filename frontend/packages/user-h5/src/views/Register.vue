<script setup lang="ts">
import { ref } from 'vue'
import { NCard, NInput, NButton, NForm, NFormItem, useMessage, NIcon } from 'naive-ui'
import { Mail, Person, Phone, Lock, ArrowBack } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { authApi } from '@shared/api'

const router = useRouter()
const message = useMessage()

const form = ref({
  username: '',
  password: '',
  confirmPassword: '',
  email: '',
  phone: ''
})

const loading = ref(false)

const handleRegister = async () => {
  if (!form.value.username) {
    message.error('请输入用户名')
    return
  }
  
  if (!form.value.password) {
    message.error('请输入密码')
    return
  }
  
  if (form.value.password !== form.value.confirmPassword) {
    message.error('两次输入的密码不一致')
    return
  }

  loading.value = true

  try {
    const res = await authApi.register(form.value.username, form.value.password, form.value.email, form.value.phone)
    if (res.code === 200) {
      message.success('注册成功，请登录')
      router.push('/login')
    } else {
      message.error(res.msg || '注册失败')
    }
  } catch (error) {
    message.error('注册失败，请检查网络连接')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen bg-gradient-to-br from-blue-500 to-purple-600">
    <div class="px-4 pt-8">
      <NButton text class="text-white" @click="router.push('/')">
        <NIcon :component="ArrowBack" />
        返回
      </NButton>
    </div>
    
    <div class="px-4 py-8">
      <NCard class="shadow-xl">
        <div class="text-center mb-6">
          <NIcon :component="Person" class="text-blue-500 mx-auto mb-3" :size="48" />
          <h2 class="text-xl font-bold">用户注册</h2>
        </div>
        
        <NForm>
          <NFormItem label="用户名">
            <NInput
              v-model:value="form.username"
              placeholder="请输入用户名"
              :prefix-icon="Person"
            />
          </NFormItem>
          <NFormItem label="密码">
            <NInput
              v-model:value="form.password"
              type="password"
              placeholder="请输入密码"
              :prefix-icon="Lock"
            />
          </NFormItem>
          <NFormItem label="确认密码">
            <NInput
              v-model:value="form.confirmPassword"
              type="password"
              placeholder="请再次输入密码"
              :prefix-icon="Lock"
            />
          </NFormItem>
          <NFormItem label="邮箱">
            <NInput
              v-model:value="form.email"
              placeholder="请输入邮箱（选填）"
              :prefix-icon="Mail"
            />
          </NFormItem>
          <NFormItem label="手机号">
            <NInput
              v-model:value="form.phone"
              placeholder="请输入手机号（选填）"
              :prefix-icon="Phone"
            />
          </NFormItem>
          <div class="mt-6">
            <NButton type="primary" block size="large" @click="handleRegister" :loading="loading">
              注册
            </NButton>
          </div>
          <div class="text-center mt-4">
            <span class="text-gray-400 text-sm">已有账号？</span>
            <a href="/login" class="text-blue-500 ml-1">立即登录</a>
          </div>
        </NForm>
      </NCard>
    </div>
  </div>
</template>

<style>
.bg-gradient-to-br {
  background: linear-gradient(135deg, #3b82f6 0%, #8b5cf6 100%);
}
</style>
