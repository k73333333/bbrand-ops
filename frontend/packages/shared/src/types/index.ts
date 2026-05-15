export interface User {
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

export interface Role {
  id: number
  name: string
  description: string
  status: number
  created_at: string
  updated_at: string
}

export interface Menu {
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
  children?: Menu[]
}

export interface LoginForm {
  username: string
  password: string
}

export interface RegisterForm {
  username: string
  password: string
  email?: string
  phone?: string
}

export interface UserForm {
  username: string
  password?: string
  email?: string
  phone?: string
  role_id?: number
  status?: number
}

export interface RoleForm {
  name: string
  description?: string
  status?: number
}

export interface MenuForm {
  parent_id?: number
  name: string
  path?: string
  component?: string
  icon?: string
  sort?: number
  status?: number
  is_menu?: number
  permission?: string
}

export interface PageParams {
  page: number
  size: number
  keyword?: string
}

export interface PageResult<T> {
  list: T[]
  total: number
}

export interface ApiResponse<T = null> {
  code: number
  msg: string
  data: T
}

export type UserStatus = 'active' | 'inactive'

export type RoleStatus = 'active' | 'inactive'

export type MenuType = 'menu' | 'button'
