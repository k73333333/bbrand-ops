import { useState, useEffect } from 'react'
import { View, Text } from '@tarojs/components'
import Taro, { useLoad } from '@tarojs/taro'
import { getUser, isLoggedIn, loadUserFromStorage } from '@/utils/store'
import './index.scss'

// 首页组件：展示商品入口、登录状态、功能导航
export default function Home() {
  // 登录状态、用户名
  const [loggedIn, setLoggedIn] = useState(false)
  const [username, setUsername] = useState('')

  // 页面加载时读取本地存储的用户信息
  useLoad(() => {
    loadUserFromStorage()
    setLoggedIn(isLoggedIn())
    setUsername(getUser().username || Taro.getStorageSync('username') || '')
  })

  // 每次页面展示时刷新登录状态
  useEffect(() => {
    const refresh = () => {
      loadUserFromStorage()
      setLoggedIn(isLoggedIn())
      setUsername(getUser().username || Taro.getStorageSync('username') || '')
    }
    refresh()
  }, [])

  // 跳转到登录页
  const handleGoLogin = () => {
    Taro.navigateTo({ url: '/pages/login/index' })
  }

  // 跳转到注册页
  const handleGoRegister = () => {
    Taro.navigateTo({ url: '/pages/register/index' })
  }

  // 跳转到个人中心（已登录）
  const handleGoProfile = () => {
    Taro.switchTab({ url: '/pages/profile/index' })
  }

  // 功能卡片点击：根据登录状态分流
  const handleFeature = (title: string) => {
    if (title === '个人中心') {
      if (loggedIn) handleGoProfile()
      else handleGoLogin()
    } else {
      Taro.showToast({ title: '功能开发中', icon: 'none' })
    }
  }

  return (
    <View className='page'>
      {/* 顶部 Header 区域 */}
      <View className='header'>
        <View className='header-left'>
          <Text className='header-logo'>🛒</Text>
          <Text className='header-title'>BBrand</Text>
        </View>
        <View className='header-right'>
          {!loggedIn ? (
            <Text className='header-login' onClick={handleGoLogin}>登录</Text>
          ) : (
            <Text className='header-user'>{username}</Text>
          )}
        </View>
      </View>

      {/* Banner 欢迎区域 */}
      <View className='banner'>
        <Text className='banner-title'>欢迎来到 BBrand</Text>
        <Text className='banner-desc'>探索我们的产品，开启您的购物之旅</Text>
      </View>

      {/* 功能导航区 */}
      <View className='features'>
        <View className='feature-item' onClick={() => handleFeature('购物商城')}>
          <Text className='feature-icon'>📦</Text>
          <Text className='feature-title'>购物商城</Text>
          <Text className='feature-desc'>浏览和购买商品</Text>
        </View>
        <View className='feature-item' onClick={() => handleFeature('我的收藏')}>
          <Text className='feature-icon'>❤️</Text>
          <Text className='feature-title'>我的收藏</Text>
          <Text className='feature-desc'>收藏喜欢的商品</Text>
        </View>
        <View className='feature-item' onClick={() => handleFeature('个人中心')}>
          <Text className='feature-icon'>👤</Text>
          <Text className='feature-title'>个人中心</Text>
          <Text className='feature-desc'>管理个人信息</Text>
        </View>
      </View>

      {/* 注册入口卡片 */}
      <View className='register-card'>
        <Text className='card-title'>新用户注册</Text>
        <Text className='card-desc'>立即注册，享受专属优惠</Text>
        <View className='card-btn' onClick={handleGoRegister}>
          <Text className='card-btn-text'>立即注册</Text>
        </View>
      </View>
    </View>
  )
}
