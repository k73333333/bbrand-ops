import Taro from '@tarojs/taro'

// 用户状态类型
export interface UserState {
  id: number | null
  username: string
  role_id: number | null
  role_name: string
}

// 全局应用状态（使用模块作用域变量作为简易状态管理）
let userState: UserState = {
  id: null,
  username: '',
  role_id: null,
  role_name: ''
}

// 订阅者列表：状态变更时通知订阅者
type Listener = () => void
const listeners: Listener[] = []

/**
 * 订阅状态变化：返回一个取消订阅的函数
 */
export function subscribe(listener: Listener): () => void {
  listeners.push(listener)
  return () => {
    const index = listeners.indexOf(listener)
    if (index !== -1) listeners.splice(index, 1)
  }
}

/**
 * 通知所有订阅者状态发生变化
 */
function notify() {
  listeners.forEach((l) => l())
}

/**
 * 设置用户信息：同时写入内存状态和本地存储
 * 注意：传入 Partial<UserState>，只更新提供的字段
 */
export function setUser(user: Partial<UserState>): void {
  userState = { ...userState, ...user }
  // 同步写入 Taro 本地存储
  if (user.id !== undefined && user.id !== null) {
    Taro.setStorageSync('userId', String(user.id))
  }
  if (user.username) {
    Taro.setStorageSync('username', user.username)
  }
  if (user.role_id !== undefined && user.role_id !== null) {
    Taro.setStorageSync('roleId', String(user.role_id))
  }
  if (user.role_name) {
    Taro.setStorageSync('roleName', user.role_name)
  }
  notify()
}

/**
 * 清除用户信息：同时清空内存状态和本地存储
 */
export function clearUser(): void {
  userState = {
    id: null,
    username: '',
    role_id: null,
    role_name: ''
  }
  // 清除 Taro 本地存储中的用户相关数据
  Taro.removeStorageSync('token')
  Taro.removeStorageSync('userId')
  Taro.removeStorageSync('username')
  Taro.removeStorageSync('roleId')
  Taro.removeStorageSync('roleName')
  notify()
}

/**
 * 从本地存储读取用户信息到内存状态（应用启动时调用一次）
 */
export function loadUserFromStorage(): void {
  const userId = Taro.getStorageSync('userId')
  const username = Taro.getStorageSync('username')
  const roleId = Taro.getStorageSync('roleId')
  const roleName = Taro.getStorageSync('roleName')

  if (userId) userState.id = parseInt(userId)
  if (username) userState.username = username
  if (roleId) userState.role_id = parseInt(roleId)
  if (roleName) userState.role_name = roleName
}

/**
 * 获取当前用户状态（只读副本）
 */
export function getUser(): UserState {
  return { ...userState }
}

/**
 * 判断用户是否已登录：依据本地存储中是否有 token
 */
export function isLoggedIn(): boolean {
  return !!Taro.getStorageSync('token')
}
