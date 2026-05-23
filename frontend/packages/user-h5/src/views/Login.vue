<script setup lang="ts">
import { ref } from 'vue'
import { NCard, NInput, NButton, NForm, NFormItem, useMessage, NIcon } from 'naive-ui'
import { Lock, Mail, Person, ArrowBack } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { authApi } from '@shared/api'
import { useStore } from '@shared/store'

const router = useRouter()
const message = useMessage()
const { setUser } = useStore()

const form = ref({
  username: '',
  password: ''
})

const loading = ref(false)

const handleLogin = async () => {
  if (!form.value.username || !form.value.password) {
    message.error('请输入用户名和密码')
    return
  }

  loading.value = true

  try {
    const res = await authApi.login(form.value.username, form.value.password)
    if (res.code === 200) {
      localStorage.setItem('token', res.data.token)
      setUser({ username: form.value.username })
      message.success('登录成功')
      router.push('/')
    } else {
      message.error(res.msg || '登录失败')
    }
  } catch (error) {
    message.error('登录失败，请检查网络连接')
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
          <h2 class="text-xl font-bold">用户登录</h2>
        </div>
        
        <NForm>
          <NFormItem label="用户名">
            <NInput
              v-model:value="form.username"
              placeholder="请输入用户名"
              :prefix-icon="Person"
              @keyup.enter="handleLogin"
            />
          </NFormItem>
          <NFormItem label="密码">
            <NInput
              v-model:value="form.password"
              type="password"
              placeholder="请输入密码"
              :prefix-icon="Lock"
              @keyup.enter="handleLogin"
            />
          </NFormItem>
          <div class="mt-6">
            <NButton type="primary" block size="large" @click="handleLogin" :loading="loading">
              <template #icon>
                <NIcon :component="Mail" />
              </template>
              登录
            </NButton>
          </div>
          <div class="text-center mt-4">
            <span class="text-gray-400 text-sm">还没有账号？</span>
            <a href="/register" class="text-blue-500 ml-1">立即注册</a>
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
