import axios, { type AxiosInstance, type AxiosResponse } from 'axios'

const baseURL = 'http://localhost:32767/api'

const instance: AxiosInstance = axios.create({
  baseURL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
})

instance.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

instance.interceptors.response.use(
  (response: AxiosResponse) => {
    if (response.data.code === 401) {
      localStorage.removeItem('token')
      window.location.href = '/login'
    }
    return response.data
  },
  (error) => {
    console.error('API request error:', error)
    return Promise.reject(error)
  }
)

export interface ApiResponse<T = null> {
  code: number
  msg: string
  data: T
}

export interface LoginResponse {
  token: string
}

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

export interface RoleInfo {
  id: number
  name: string
  description: string
  status: number
  created_at: string
  updated_at: string
}

export interface MenuInfo {
  id: number
  parent_id: number
  name: string
  path: string
  component: string
  icon: string
  sort: number
  status: number
  is_menu: number
  permission: string
  children?: MenuInfo[]
}

export interface DealerInfo {
  id: number
  name: string
  short_name: string
  contact: string
  phone: string
  email: string
  address: string
  province: string
  city: string
  district: string
  level: number
  status: number
  user_id: number
  created_at: string
  updated_at: string
}

export interface DealerApplyInfo {
  id: number
  name: string
  phone: string
  email: string
  company_name: string
  address: string
  province: string
  city: string
  district: string
  business_license: string
  remark: string
  status: number
  audit_user: string
  audit_time: string
  audit_remark: string
  created_at: string
  updated_at: string
}

export interface PageResponse<T> {
  list: T[]
  total: number
}

export const authApi = {
  login: (username: string, password: string): Promise<ApiResponse<LoginResponse>> =>
    instance.post('/auth/login', { username, password }),

  register: (username: string, password: string, email?: string, phone?: string): Promise<ApiResponse<{ id: number }>> =>
    instance.post('/auth/register', { username, password, email, phone }),

  logout: (): Promise<ApiResponse> =>
    instance.post('/auth/logout'),

  refresh: (token: string): Promise<ApiResponse<LoginResponse>> =>
    instance.post('/auth/refresh', { token })
}

export const userApi = {
  list: (page: number, size: number, keyword?: string): Promise<ApiResponse<PageResponse<UserInfo>>> =>
    instance.get('/admin/user/list', { params: { page, size, keyword } }),

  info: (id: number): Promise<ApiResponse<UserInfo>> =>
    instance.get(`/admin/user/info/${id}`),

  create: (data: { username: string; password: string; email?: string; phone?: string; role_id?: number; status?: number }): Promise<ApiResponse<{ id: number }>> =>
    instance.post('/admin/user/create', data),

  update: (id: number, data: Partial<{ username: string; password: string; email: string; phone: string; role_id: number; status: number }>): Promise<ApiResponse> =>
    instance.put(`/admin/user/update/${id}`, data),

  delete: (id: number): Promise<ApiResponse> =>
    instance.delete(`/admin/user/delete/${id}`),

  assignRole: (userId: number, roleId: number): Promise<ApiResponse> =>
    instance.post(`/admin/user/role/${userId}`, { role_id: roleId })
}

export const roleApi = {
  list: (): Promise<ApiResponse<RoleInfo[]>> =>
    instance.get('/admin/role/list'),

  info: (id: number): Promise<ApiResponse<RoleInfo>> =>
    instance.get(`/admin/role/info/${id}`),

  create: (name: string, description?: string, status?: number): Promise<ApiResponse<{ id: number }>> =>
    instance.post('/admin/role/create', { name, description, status }),

  update: (id: number, data: Partial<{ name: string; description: string; status: number }>): Promise<ApiResponse> =>
    instance.put(`/admin/role/update/${id}`, data),

  delete: (id: number): Promise<ApiResponse> =>
    instance.delete(`/admin/role/delete/${id}`)
}

export const menuApi = {
  tree: (params?: { role_id?: number; keyword?: string }): Promise<ApiResponse<MenuInfo[]>> =>
    instance.get('/admin/menu/tree', { params }),

  list: (): Promise<ApiResponse<MenuInfo[]>> =>
    instance.get('/admin/menu/list'),

  info: (id: number): Promise<ApiResponse<MenuInfo>> =>
    instance.get(`/admin/menu/info/${id}`),

  create: (data: { parent_id?: number; name: string; path?: string; component?: string; icon?: string; sort?: number; status?: number; is_menu?: number; permission?: string }): Promise<ApiResponse<{ id: number }>> =>
    instance.post('/admin/menu/create', data),

  update: (id: number, data: Partial<{ parent_id: number; name: string; path: string; component: string; icon: string; sort: number; status: number; is_menu: number; permission: string }>): Promise<ApiResponse> =>
    instance.put(`/admin/menu/update/${id}`, data),

  delete: (id: number): Promise<ApiResponse> =>
    instance.delete(`/admin/menu/delete/${id}`)
}

export const statsApi = {
  overview: (): Promise<ApiResponse<{ total_users: number; active_users: number; total_roles: number; total_menus: number }>> =>
    instance.get('/admin/stats/overview'),

  user: (): Promise<ApiResponse<{ total: number; today_new: number; week_new: number; month_new: number }>> =>
    instance.get('/admin/stats/user'),

  access: (): Promise<ApiResponse<{ today_count: number; week_count: number; month_count: number }>> =>
    instance.get('/admin/stats/access'),

  product: (): Promise<ApiResponse<{ total_product: number; active_product: number; presale_product: number; total_sales: number; total_profit: number }>> =>
    instance.get('/admin/stats/product')
}

export const dealerApi = {
  list: (page: number, size: number, name?: string, phone?: string, status?: number): Promise<ApiResponse<PageResponse<DealerInfo>>> =>
    instance.get('/admin/dealer/list', { params: { page, size, name, phone, status } }),

  info: (id: number): Promise<ApiResponse<DealerInfo>> =>
    instance.get(`/admin/dealer/info/${id}`),

  create: (data: { name: string; short_name?: string; contact?: string; phone?: string; email?: string; address?: string; province?: string; city?: string; district?: string; level?: number; status?: number }): Promise<ApiResponse<{ id: number }>> =>
    instance.post('/admin/dealer/create', data),

  update: (id: number, data: Partial<{ name: string; short_name: string; contact: string; phone: string; email: string; address: string; province: string; city: string; district: string; level: number; status: number }>): Promise<ApiResponse> =>
    instance.put(`/admin/dealer/update/${id}`, data),

  delete: (id: number): Promise<ApiResponse> =>
    instance.delete(`/admin/dealer/delete/${id}`),

  applyList: (page: number, size: number, status?: number): Promise<ApiResponse<PageResponse<DealerApplyInfo>>> =>
    instance.get('/admin/dealer/apply/list', { params: { page, size, status } }),

  applyInfo: (id: number): Promise<ApiResponse<DealerApplyInfo>> =>
    instance.get(`/admin/dealer/apply/info/${id}`),

  applyCreate: (data: { name: string; phone: string; email?: string; company_name?: string; address?: string; province?: string; city?: string; district?: string; business_license?: string; remark?: string }): Promise<ApiResponse<{ id: number }>> =>
    instance.post('/admin/dealer/apply/create', data),

  applyAudit: (id: number, data: { status: number; audit_remark?: string }): Promise<ApiResponse> =>
    instance.post(`/admin/dealer/apply/audit/${id}`, data)
}

export const logApi = {
  record: (data: { user_id?: number; username?: string; module?: string; action?: string; content?: string; ip?: string; user_agent?: string }): Promise<ApiResponse> =>
    instance.post('/log/record', data)
}

export default instance
