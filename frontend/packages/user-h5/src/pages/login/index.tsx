import { useState } from 'react'
import { View, Text, Input } from '@tarojs/components'
import Taro from '@tarojs/taro'
import { authApi } from '@/utils/api'
import { setUser } from '@/utils/store'
import './index.scss'

// 登录页面：用户输入用户名密码 → 调用登录接口 → 保存 token → 跳转首页
export default function Login() {
  // 表单数据：用户名、密码
  const [form, setForm] = useState({ username: '', password: '' })
  // 请求加载状态
  const [loading, setLoading] = useState(false)

  // 更新用户名
  const onUsernameInput = (e: any) => {
    setForm({ ...form, username: e.detail.value })
  }

  // 更新密码
  const onPasswordInput = (e: any) => {
    setForm({ ...form, password: e.detail.value })
  }

  // 处理登录
  const handleLogin = async () => {
    // 基础校验：用户名和密码不能为空
    if (!form.username || !form.password) {
      Taro.showToast({ title: '请输入用户名和密码', icon: 'none' })
      return
    }

    setLoading(true)
    try {
      const res = await authApi.login(form.username, form.password)
      if (res.code === 200) {
        // 保存 token 到本地存储
        Taro.setStorageSync('token', res.data.token)
        // 保存用户信息到 store
        setUser({ username: form.username })
        Taro.showToast({ title: '登录成功', icon: 'success' })
        // 1.5 秒后跳转首页 tabBar
        setTimeout(() => {
          Taro.switchTab({ url: '/pages/home/index' })
        }, 1500)
      } else {
        Taro.showToast({ title: res.msg || '登录失败', icon: 'none' })
      }
    } catch (error) {
      Taro.showToast({ title: '登录失败，请检查网络连接', icon: 'none' })
    } finally {
      setLoading(false)
    }
  }

  // 跳转注册页
  const handleGoRegister = () => {
    Taro.navigateTo({ url: '/pages/register/index' })
  }

  // 返回首页
  const handleBack = () => {
    Taro.switchTab({ url: '/pages/home/index' })
  }

  return (
    <View className='page'>
      {/* 顶部返回 */}
      <View className='top-bar'>
        <View className='back-btn' onClick={handleBack}>
          <Text className='back-arrow'>←</Text>
          <Text className='back-text'>返回</Text>
        </View>
      </View>

      {/* 登录卡片 */}
      <View className='login-card'>
        <View className='avatar'>
          <Text className='avatar-icon'>👤</Text>
        </View>
        <Text className='card-title'>用户登录</Text>

        {/* 用户名输入 */}
        <View className='form-item'>
          <Text className='form-label'>用户名</Text>
          <Input
            className='form-input'
            type='text'
            value={form.username}
            placeholder='请输入用户名'
            onInput={onUsernameInput}
            confirmType='done'
          />
        </View>

        {/* 密码输入 */}
        <View className='form-item'>
          <Text className='form-label'>密码</Text>
          <Input
            className='form-input'
            type='password'
            password
            value={form.password}
            placeholder='请输入密码'
            onInput={onPasswordInput}
            confirmType='done'
            onConfirm={handleLogin}
          />
        </View>

        {/* 登录按钮 */}
        <View className={`login-btn ${loading ? 'disabled' : ''}`} onClick={handleLogin}>
          <Text className='login-btn-text'>{loading ? '登录中...' : '登录'}</Text>
        </View>

        {/* 注册提示 */}
        <View className='register-tip'>
          <Text className='tip-text'>还没有账号？</Text>
          <Text className='register-link' onClick={handleGoRegister}>立即注册</Text>
        </View>
      </View>
    </View>
  )
}
