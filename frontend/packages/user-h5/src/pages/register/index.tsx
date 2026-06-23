import { useState } from 'react'
import { View, Text, Input } from '@tarojs/components'
import Taro from '@tarojs/taro'
import { authApi } from '@/utils/api'
import './index.scss'

// 注册页面：用户输入用户名、密码、邮箱、手机号 → 调用注册接口 → 跳转登录页
export default function Register() {
  // 表单数据
  const [form, setForm] = useState({
    username: '',
    password: '',
    confirmPassword: '',
    email: '',
    phone: ''
  })
  // 请求加载状态
  const [loading, setLoading] = useState(false)

  // 通用字段更新：根据字段名更新对应值
  const updateField = (field: keyof typeof form) => (e: any) => {
    setForm({ ...form, [field]: e.detail.value })
  }

  // 处理注册
  const handleRegister = async () => {
    // 用户名非空校验
    if (!form.username) {
      Taro.showToast({ title: '请输入用户名', icon: 'none' })
      return
    }
    // 密码非空校验
    if (!form.password) {
      Taro.showToast({ title: '请输入密码', icon: 'none' })
      return
    }
    // 两次密码一致性校验
    if (form.password !== form.confirmPassword) {
      Taro.showToast({ title: '两次输入的密码不一致', icon: 'none' })
      return
    }

    setLoading(true)
    try {
      const res = await authApi.register(form.username, form.password, form.email, form.phone)
      if (res.code === 200) {
        Taro.showToast({ title: '注册成功，请登录', icon: 'success' })
        // 1.5 秒后跳转登录页
        setTimeout(() => {
          Taro.navigateTo({ url: '/pages/login/index' })
        }, 1500)
      } else {
        Taro.showToast({ title: res.msg || '注册失败', icon: 'none' })
      }
    } catch (error) {
      Taro.showToast({ title: '注册失败，请检查网络连接', icon: 'none' })
    } finally {
      setLoading(false)
    }
  }

  // 跳转登录页
  const handleGoLogin = () => {
    Taro.navigateTo({ url: '/pages/login/index' })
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

      {/* 注册卡片 */}
      <View className='register-card'>
        <View className='avatar'>
          <Text className='avatar-icon'>📝</Text>
        </View>
        <Text className='card-title'>用户注册</Text>

        {/* 用户名 */}
        <View className='form-item'>
          <Text className='form-label'>用户名</Text>
          <Input
            className='form-input'
            type='text'
            value={form.username}
            placeholder='请输入用户名'
            onInput={updateField('username')}
          />
        </View>

        {/* 密码 */}
        <View className='form-item'>
          <Text className='form-label'>密码</Text>
          <Input
            className='form-input'
            type='password'
            password
            value={form.password}
            placeholder='请输入密码'
            onInput={updateField('password')}
          />
        </View>

        {/* 确认密码 */}
        <View className='form-item'>
          <Text className='form-label'>确认密码</Text>
          <Input
            className='form-input'
            type='password'
            password
            value={form.confirmPassword}
            placeholder='请再次输入密码'
            onInput={updateField('confirmPassword')}
          />
        </View>

        {/* 邮箱 */}
        <View className='form-item'>
          <Text className='form-label'>邮箱（选填）</Text>
          <Input
            className='form-input'
            type='text'
            value={form.email}
            placeholder='请输入邮箱'
            onInput={updateField('email')}
          />
        </View>

        {/* 手机号 */}
        <View className='form-item'>
          <Text className='form-label'>手机号（选填）</Text>
          <Input
            className='form-input'
            type='text'
            value={form.phone}
            placeholder='请输入手机号'
            onInput={updateField('phone')}
          />
        </View>

        {/* 注册按钮 */}
        <View className={`register-btn ${loading ? 'disabled' : ''}`} onClick={handleRegister}>
          <Text className='register-btn-text'>{loading ? '注册中...' : '注册'}</Text>
        </View>

        {/* 登录提示 */}
        <View className='login-tip'>
          <Text className='tip-text'>已有账号？</Text>
          <Text className='login-link' onClick={handleGoLogin}>立即登录</Text>
        </View>
      </View>
    </View>
  )
}
