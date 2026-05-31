<script setup lang="ts">
import { ref } from 'vue'
import {
  NCard,
  NInput,
  NButton,
  NForm,
  NFormItem,
  useMessage,
  NIcon
} from 'naive-ui'
import { Lock, Mail, Person, Storefront } from '@vicons/ionicons5'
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
      router.push('/dashboard')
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
  <div class="min-h-screen flex items-center justify-center bg-gradient-to-br from-orange-500 to-red-600">
    <NCard class="w-96 shadow-2xl" title="经销商登录">
      <div class="flex items-center justify-center mb-4">
        <NIcon :component="Storefront" class="text-orange-500" :size="48" />
      </div>
      <NForm>
        <NFormItem label="用户名" path="username">
          <NInput
            v-model:value="form.username"
            placeholder="请输入用户名"
            :prefix-icon="Person"
            @keyup.enter="handleLogin"
          />
        </NFormItem>
        <NFormItem label="密码" path="password">
          <NInput
            v-model:value="form.password"
            type="password"
            placeholder="请输入密码"
            :prefix-icon="Lock"
            @keyup.enter="handleLogin"
          />
        </NFormItem>
        <div class="flex justify-center mt-6">
          <NButton type="primary" size="large" @click="handleLogin" :loading="loading">
            <template #icon>
              <NIcon :component="Mail" />
            </template>
            登录
          </NButton>
        </div>
        <div class="text-center mt-4 text-gray-400 text-sm">
          默认账号: dealer / dealer
        </div>
      </NForm>
    </NCard>
  </div>
</template>

<style>
.bg-gradient-to-br {
  background: linear-gradient(135deg, #f97316 0%, #dc2626 100%);
}
</style>
