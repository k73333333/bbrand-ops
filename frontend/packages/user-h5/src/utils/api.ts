import Taro from '@tarojs/taro'

// API 响应基础类型
export interface ApiResponse<T = null> {
  code: number
  msg: string
  data: T
}

// 登录接口响应类型
export interface LoginResponse {
  token: string
}

// 用户信息类型
export interface UserInfo {
  id: number
  username: string
  email: string
  phone: string
  role_id: number
  role_name: string
  status: number
  created_at: string
  updated_at: string
}

// 分页响应类型
export interface PageResponse<T> {
  list: T[]
  total: number
}

// API 基础地址：后端服务运行在 localhost:32767
const BASE_URL = 'http://localhost:32767/api'

/**
 * 通用请求方法：基于 Taro.request 封装
 * - 自动在请求头中携带 token（从本地存储读取）
 * - 统一的错误处理和返回值解析
 * @param url 请求路径（相对于 BASE_URL）
 * @param method HTTP 方法
 * @param data 请求体参数或 query 参数
 */
async function request<T>(
  url: string,
  method: 'GET' | 'POST' | 'PUT' | 'DELETE' = 'GET',
  data?: Record<string, any>
): Promise<ApiResponse<T>> {
  // 从 Taro 本地存储读取 token，加入请求头
  const token = Taro.getStorageSync('token')
  const headers: Record<string, string> = {
    'Content-Type': 'application/json'
  }
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  try {
    const response = await Taro.request<ApiResponse<T>>({
      url: BASE_URL + url,
      method,
      data,
      header: headers,
      timeout: 10000
    })

    // 处理 401 未授权：清除 token 并跳转到登录页
    if (response.statusCode === 401 || (response.data && response.data.code === 401)) {
      Taro.removeStorageSync('token')
      Taro.removeStorageSync('username')
      Taro.showToast({ title: '登录已过期，请重新登录', icon: 'none' })
      setTimeout(() => {
        Taro.navigateTo({ url: '/pages/login/index' })
      }, 1500)
    }

    return response.data as ApiResponse<T>
  } catch (error) {
    console.error('请求出错:', error)
    Taro.showToast({ title: '网络连接失败', icon: 'none' })
    throw error
  }
}

// === 认证相关接口 ===
export const authApi = {
  // 用户登录：发送用户名和密码
  login: (username: string, password: string) =>
    request<LoginResponse>('/auth/login', 'POST', { username, password }),

  // 用户注册：发送用户基本信息
  register: (username: string, password: string, email?: string, phone?: string) =>
    request<{ id: number }>('/auth/register', 'POST', { username, password, email, phone }),

  logout: () => request('/auth/logout', 'POST')
}

// === 用户相关接口 ===
export const userApi = {
  // 获取用户列表（分页）
  list: (page: number, size: number, keyword?: string) =>
    request<PageResponse<UserInfo>>('/admin/user/list', 'GET', { page, size, keyword }),

  // 获取单个用户信息
  info: (id: number) =>
    request<UserInfo>(`/admin/user/info/${id}`, 'GET')
}
