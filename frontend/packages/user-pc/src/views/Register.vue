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
  <div class="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-500 to-purple-600">
    <NCard class="w-96 shadow-2xl" title="用户注册">
      <NForm>
        <NFormItem label="用户名" path="username">
          <NInput
            v-model:value="form.username"
            placeholder="请输入用户名"
            :prefix-icon="Person"
          />
        </NFormItem>
        <NFormItem label="密码" path="password">
          <NInput
            v-model:value="form.password"
            type="password"
            placeholder="请输入密码"
            :prefix-icon="Lock"
          />
        </NFormItem>
        <NFormItem label="确认密码" path="confirmPassword">
          <NInput
            v-model:value="form.confirmPassword"
            type="password"
            placeholder="请再次输入密码"
            :prefix-icon="Lock"
          />
        </NFormItem>
        <NFormItem label="邮箱" path="email">
          <NInput
            v-model:value="form.email"
            placeholder="请输入邮箱（选填）"
            :prefix-icon="Mail"
          />
        </NFormItem>
        <NFormItem label="手机号" path="phone">
          <NInput
            v-model:value="form.phone"
            placeholder="请输入手机号（选填）"
            :prefix-icon="Phone"
          />
        </NFormItem>
        <div class="flex justify-center mt-6">
          <NButton type="primary" size="large" @click="handleRegister" :loading="loading">
            <template #icon>
              <NIcon :component="Mail" />
            </template>
            注册
          </NButton>
        </div>
        <div class="text-center mt-4">
          <span class="text-gray-400 text-sm">已有账号？</span>
          <a href="/login" class="text-blue-500 ml-2">立即登录</a>
        </div>
      </NForm>
    </NCard>
  </div>
</template>

<style>
.bg-gradient-to-br {
  background: linear-gradient(135deg, #3b82f6 0%, #8b5cf6 100%);
}
</style>
