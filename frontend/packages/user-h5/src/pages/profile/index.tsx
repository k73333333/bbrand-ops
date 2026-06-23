import { useState, useEffect } from 'react'
import { View, Text, Input } from '@tarojs/components'
import Taro, { useLoad } from '@tarojs/taro'
import { userApi } from '@/utils/api'
import { clearUser, getUser, isLoggedIn, loadUserFromStorage, setUser } from '@/utils/store'
import type { UserInfo } from '@/utils/api'
import './index.scss'

// 个人中心页面：展示用户基本信息、允许编辑用户信息、提供退出登录入口
export default function Profile() {
  // 用户信息状态
  const [userInfo, setUserInfo] = useState<UserInfo>({
    id: 0,
    username: '',
    email: '',
    phone: '',
    role_id: 0,
    role_name: '',
    status: 1,
    created_at: '',
    updated_at: ''
  })
  // 编辑模式标志
  const [editing, setEditing] = useState(false)
  // 显示当前登录用户名（从 store / 本地存储读取）
  const [displayName, setDisplayName] = useState('')

  // 页面加载：检查登录状态、拉取用户详情
  useLoad(() => {
    // 未登录则跳转登录页
    if (!isLoggedIn()) {
      Taro.showToast({ title: '请先登录', icon: 'none' })
      setTimeout(() => {
        Taro.navigateTo({ url: '/pages/login/index' })
      }, 1500)
      return
    }
    // 从 store 恢复用户信息
    loadUserFromStorage()
    const user = getUser()
    setDisplayName(user.username || Taro.getStorageSync('username') || '')
  })

  // 组件挂载后，尝试从用户列表接口拉取用户详细信息
  useEffect(() => {
    if (isLoggedIn()) {
      userApi.list(1, 1)
        .then((res) => {
          if (res.code === 200 && res.data.list.length > 0) {
            setUserInfo(res.data.list[0])
          }
        })
        .catch(() => {
          Taro.showToast({ title: '获取用户信息失败', icon: 'none' })
        })
    }
  }, [])

  // 进入编辑模式
  const handleEdit = () => {
    setEditing(true)
  }

  // 保存编辑信息：简单展示保存成功提示
  const handleSave = () => {
    setEditing(false)
    setUser({ username: userInfo.username })
    setDisplayName(userInfo.username)
    Taro.showToast({ title: '信息已更新', icon: 'success' })
  }

  // 取消编辑
  const handleCancel = () => {
    setEditing(false)
  }

  // 字段更新：用户输入时同步更新 userInfo
  const updateField = (field: keyof UserInfo) => (e: any) => {
    setUserInfo({ ...userInfo, [field]: e.detail.value })
  }

  // 退出登录：清除本地用户数据并跳转首页
  const handleLogout = () => {
    clearUser()
    Taro.showToast({ title: '退出成功', icon: 'success' })
    setTimeout(() => {
      Taro.switchTab({ url: '/pages/home/index' })
    }, 1500)
  }

  return (
    <View className='page'>
      {/* 顶部栏 */}
      <View className='header'>
        <Text className='header-title'>个人中心</Text>
        <Text className='header-logout' onClick={handleLogout}>退出</Text>
      </View>

      {/* 用户信息卡片 */}
      <View className='user-card'>
        <View className='user-info'>
          <View className='avatar'>
            <Text className='avatar-icon'>👤</Text>
          </View>
          <View className='info-content'>
            <Text className='username'>{displayName || userInfo.username}</Text>
            <Text className='role'>{userInfo.role_name || '普通用户'}</Text>
          </View>
        </View>

        <View className='action-row'>
          {!editing ? (
            <View className='action-btn' onClick={handleEdit}>
              <Text className='action-btn-text'>编辑资料</Text>
            </View>
          ) : (
            <>
              <View className='action-btn primary' onClick={handleSave}>
                <Text className='action-btn-text'>保存</Text>
              </View>
              <View className='action-btn' onClick={handleCancel}>
                <Text className='action-btn-text'>取消</Text>
              </View>
            </>
          )}
        </View>
      </View>

      {/* 用户详情表单 */}
      <View className='form-card'>
        <View className='form-item'>
          <Text className='form-label'>用户名</Text>
          {editing ? (
            <Input
              className='form-input'
              value={userInfo.username}
              onInput={updateField('username')}
            />
          ) : (
            <View className='form-value'>{userInfo.username || '-'}</View>
          )}
        </View>

        <View className='form-item'>
          <Text className='form-label'>邮箱</Text>
          {editing ? (
            <Input
              className='form-input'
              value={userInfo.email}
              placeholder='暂无邮箱'
              onInput={updateField('email')}
            />
          ) : (
            <View className='form-value'>{userInfo.email || '-'}</View>
          )}
        </View>

        <View className='form-item'>
          <Text className='form-label'>手机号</Text>
          {editing ? (
            <Input
              className='form-input'
              value={userInfo.phone}
              placeholder='暂无手机号'
              onInput={updateField('phone')}
            />
          ) : (
            <View className='form-value'>{userInfo.phone || '-'}</View>
          )}
        </View>

        <View className='form-item'>
          <Text className='form-label'>注册时间</Text>
          <View className='form-value'>{userInfo.created_at || '-'}</View>
        </View>
      </View>
    </View>
  )
}
