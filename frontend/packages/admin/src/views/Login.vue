<script setup lang="ts">
import { ref } from 'vue'
import {
  NCard,
  NInput,
  NButton,
  NForm,
  NFormItem,
  useMessage,
  NIcon,
  NCheckbox
} from 'naive-ui'
import { LockClosed, Mail, Person, Eye, EyeOff } from '@vicons/ionicons5'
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
const showPassword = ref(false)
const rememberMe = ref(false)

const handleLogin = async () => {
  console.log('===== 登录调试开始 =====')
  console.log('用户名:', form.value.username)
  console.log('密码:', form.value.password)
  
  if (!form.value.username || !form.value.password) {
    console.log('错误: 用户名或密码为空')
    message.error('请输入用户名和密码')
    return
  }

  loading.value = true
  console.log('开始调用登录接口...')
    debugger

  try {
    const res = await authApi.login(form.value.username, form.value.password)
    debugger
    console.log('接口响应:', res)
    
    if (res.code === 200) {
      console.log('登录成功，token:', res.data.token)
      localStorage.setItem('token', res.data.token)
      console.log('token已保存到localStorage')
      
      if (rememberMe.value) {
        localStorage.setItem('rememberUsername', form.value.username)
      } else {
        localStorage.removeItem('rememberUsername')
      }
      
      setUser({ username: form.value.username })
      console.log('用户状态已更新')
      
      message.success('登录成功')
      console.log('准备跳转到 /dashboard')
      router.push('/dashboard').then(() => {
        console.log('跳转成功')
      }).catch((err) => {
        console.error('跳转失败:', err)
      })
    } else {
      console.log('登录失败，错误信息:', res.msg)
      message.error(res.msg || '登录失败')
    }
  } catch (error) {
    console.error('登录请求异常:', error)
    message.error('登录失败，请检查网络连接')
  } finally {
    loading.value = false
    console.log('===== 登录调试结束 =====')
  }
}

const togglePassword = () => {
  showPassword.value = !showPassword.value
}
</script>

<template>
  <div class="login-container">
    <div class="login-bg"></div>
    <div class="decorations">
      <div class="decoration-circle circle-1"></div>
      <div class="decoration-circle circle-2"></div>
      <div class="decoration-circle circle-3"></div>
    </div>
    <div class="login-wrapper">
      <div class="login-card">
        <div class="login-header">
          <div class="logo-wrapper">
            <div class="logo-icon">
              <NIcon :component="Mail" size="32" />
            </div>
            <div class="logo-text">
              <h1>BBrand</h1>
              <p>管理后台</p>
            </div>
          </div>
        </div>
        
        <NForm class="login-form">
          <NFormItem label="用户名" path="username" class="form-item">
            <div class="input-wrapper">
              <NIcon :component="Person" class="input-icon" />
              <NInput
                v-model:value="form.username"
                placeholder="请输入用户名"
                class="login-input"
                @keyup.enter="handleLogin"
              />
            </div>
          </NFormItem>
          
          <NFormItem label="密码" path="password" class="form-item">
            <div class="input-wrapper">
              <NIcon :component="LockClosed" class="input-icon" />
              <NInput
                v-model:value="form.password"
                :type="showPassword ? 'text' : 'password'"
                placeholder="请输入密码"
                class="login-input"
                @keyup.enter="handleLogin"
              />
              <button class="toggle-password" @click="togglePassword">
                <NIcon :component="showPassword ? EyeOff : Eye" size="18" />
              </button>
            </div>
          </NFormItem>
          
          <div class="login-options">
            <NCheckbox v-model:checked="rememberMe">
              记住我
            </NCheckbox>
            <a href="#" class="forgot-password">忘记密码?</a>
          </div>
          
          <NButton 
            type="primary" 
            size="large" 
            class="login-btn"
            @click.stop.prevent="handleLogin" 
            :loading="loading"
          >
            <template #icon>
              <NIcon :component="Mail" size="18" />
            </template>
            登 录
          </NButton>
          
          <div class="login-footer">
            <p class="hint-text">默认账号: admin / admin</p>
            <div class="divider">
              <span>或</span>
            </div>
            <button class="register-btn">
              立即注册
            </button>
          </div>
        </NForm>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
  background: linear-gradient(135deg, #f8fafc 0%, #e8f4f8 50%, #f0fdf4 100%);
}

.login-bg {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: 
    radial-gradient(circle at 20% 80%, rgba(147, 197, 253, 0.3) 0%, transparent 50%),
    radial-gradient(circle at 80% 20%, rgba(167, 243, 208, 0.3) 0%, transparent 50%),
    radial-gradient(circle at 40% 40%, rgba(224, 231, 254, 0.4) 0%, transparent 40%);
  pointer-events: none;
}

.login-wrapper {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 420px;
  padding: 20px;
}

.login-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 24px;
  padding: 40px;
  box-shadow: 
    0 4px 20px rgba(0, 0, 0, 0.05),
    0 8px 32px rgba(0, 0, 0, 0.03),
    inset 0 1px 0 rgba(255, 255, 255, 0.8);
  border: 1px solid rgba(255, 255, 255, 0.6);
}

.login-header {
  text-align: center;
  margin-bottom: 40px;
}

.logo-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
}

.logo-icon {
  width: 48px;
  height: 48px;
  border-radius: 16px;
  background: linear-gradient(135deg, #60a5fa 0%, #34d399 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  box-shadow: 0 4px 16px rgba(96, 165, 250, 0.4);
}

.logo-text h1 {
  font-size: 24px;
  font-weight: 700;
  color: #1e293b;
  margin: 0;
  letter-spacing: -0.5px;
}

.logo-text p {
  font-size: 13px;
  color: #94a3b8;
  margin: 2px 0 0 0;
}

.login-form {
  width: 100%;
}

.form-item {
  margin-bottom: 20px;
}

.form-item .n-form-item-label {
  font-size: 14px;
  font-weight: 500;
  color: #475569;
  margin-bottom: 8px;
}

.input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
}

.input-icon {
  position: absolute;
  left: 14px;
  color: #94a3b8;
  font-size: 18px;
}

.login-input {
  width: 100%;
  height: 48px;
  padding-left: 44px;
  padding-right: 16px;
  border-radius: 12px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  font-size: 14px;
  transition: all 0.3s ease;
}

.login-input:focus {
  border-color: #60a5fa;
  box-shadow: 0 0 0 3px rgba(96, 165, 250, 0.1);
  background: white;
}

.toggle-password {
  position: absolute;
  right: 14px;
  background: none;
  border: none;
  color: #94a3b8;
  cursor: pointer;
  padding: 4px;
  border-radius: 8px;
  transition: all 0.2s ease;
}

.toggle-password:hover {
  color: #60a5fa;
  background: rgba(96, 165, 250, 0.1);
}

.login-options {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.login-options .n-checkbox {
  font-size: 13px;
  color: #64748b;
}

.login-options .n-checkbox .n-checkbox-box {
  border-radius: 6px;
}

.forgot-password {
  font-size: 13px;
  color: #60a5fa;
  text-decoration: none;
  transition: color 0.2s ease;
}

.forgot-password:hover {
  color: #3b82f6;
  text-decoration: underline;
}

.login-btn {
  width: 100%;
  height: 48px;
  border-radius: 12px;
  font-size: 15px;
  font-weight: 600;
  background: linear-gradient(135deg, #3b82f6 0%, #22c55e 100%);
  border: none;
  box-shadow: 0 4px 16px rgba(59, 130, 246, 0.4);
  transition: all 0.3s ease;
}

.login-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 24px rgba(59, 130, 246, 0.5);
}

.login-btn:active {
  transform: translateY(0);
}

.login-footer {
  margin-top: 32px;
  text-align: center;
}

.hint-text {
  font-size: 12px;
  color: #94a3b8;
  margin: 0 0 20px 0;
  padding: 8px 16px;
  background: #f1f5f9;
  border-radius: 8px;
  display: inline-block;
}

.divider {
  display: flex;
  align-items: center;
  margin: 20px 0;
  color: #cbd5e1;
  font-size: 12px;
}

.divider::before,
.divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: linear-gradient(to right, transparent, #cbd5e1, transparent);
}

.divider span {
  padding: 0 16px;
}

.register-btn {
  width: 100%;
  height: 44px;
  border-radius: 12px;
  border: 1px solid #e2e8f0;
  background: white;
  color: #64748b;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s ease;
}

.register-btn:hover {
  border-color: #60a5fa;
  color: #3b82f6;
  background: rgba(96, 165, 250, 0.05);
}

.login-card {
  position: relative;
}

.decorations {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  pointer-events: none;
  z-index: 0;
  overflow: hidden;
}

.decoration-circle {
  position: absolute;
  border-radius: 50%;
  filter: blur(25px);
}

.circle-1 {
  width: 250px;
  height: 250px;
  top: calc(50% - 200px);
  right: calc(50% - 400px);
  background: linear-gradient(135deg, rgba(96, 165, 250, 0.25), rgba(147, 197, 253, 0.2));
  animation: float1 8s ease-in-out infinite;
}

.circle-2 {
  width: 200px;
  height: 200px;
  bottom: calc(50% - 180px);
  left: calc(50% - 380px);
  background: linear-gradient(135deg, rgba(52, 211, 153, 0.25), rgba(167, 243, 208, 0.2));
  animation: float2 10s ease-in-out infinite;
}

.circle-3 {
  width: 150px;
  height: 150px;
  top: calc(50% + 50px);
  right: calc(50% - 350px);
  background: linear-gradient(135deg, rgba(192, 132, 252, 0.2), rgba(224, 231, 254, 0.25));
  animation: float3 12s ease-in-out infinite;
}

@keyframes float1 {
  0%, 100% {
    transform: translate(0, 0) scale(1);
    opacity: 0.6;
  }
  50% {
    transform: translate(-20px, -20px) scale(1.1);
    opacity: 0.8;
  }
}

@keyframes float2 {
  0%, 100% {
    transform: translate(0, 0) scale(1);
    opacity: 0.5;
  }
  50% {
    transform: translate(25px, 15px) scale(0.9);
    opacity: 0.7;
  }
}

@keyframes float3 {
  0%, 100% {
    transform: translate(0, 0) rotate(0deg);
    opacity: 0.4;
  }
  50% {
    transform: translate(-15px, 25px) rotate(180deg);
    opacity: 0.6;
  }
}

@media (max-width: 480px) {
  .login-card {
    padding: 30px 24px;
    margin: 16px;
  }
  
  .logo-icon {
    width: 40px;
    height: 40px;
  }
  
  .logo-text h1 {
    font-size: 20px;
  }
}
</style>
