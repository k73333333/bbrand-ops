import { reactive } from 'vue'

interface UserState {
  id: number | null
  username: string
  role_id: number | null
  role_name: string
}

interface AppState {
  user: UserState
  sidebarCollapsed: boolean
  menus: MenuItem[]
}

interface MenuItem {
  id: number
  parent_id: number
  name: string
  path: string
  component: string
  icon: string
  children?: MenuItem[]
}

const state = reactive<AppState>({
  user: {
    id: null,
    username: '',
    role_id: null,
    role_name: ''
  },
  sidebarCollapsed: false,
  menus: []
})

export function useStore() {
  const setUser = (user: Partial<UserState>) => {
    Object.assign(state.user, user)
    if (user.id !== undefined) {
      localStorage.setItem('userId', String(user.id))
    }
    if (user.username) {
      localStorage.setItem('username', user.username)
    }
    if (user.role_id !== undefined) {
      localStorage.setItem('roleId', String(user.role_id))
    }
    if (user.role_name) {
      localStorage.setItem('roleName', user.role_name)
    }
  }

  const clearUser = () => {
    state.user = {
      id: null,
      username: '',
      role_id: null,
      role_name: ''
    }
    localStorage.removeItem('token')
    localStorage.removeItem('userId')
    localStorage.removeItem('username')
    localStorage.removeItem('roleId')
    localStorage.removeItem('roleName')
  }

  const loadUserFromStorage = () => {
    const userId = localStorage.getItem('userId')
    const username = localStorage.getItem('username')
    const roleId = localStorage.getItem('roleId')
    const roleName = localStorage.getItem('roleName')
    
    if (userId) {
      state.user.id = parseInt(userId)
    }
    if (username) {
      state.user.username = username
    }
    if (roleId) {
      state.user.role_id = parseInt(roleId)
    }
    if (roleName) {
      state.user.role_name = roleName
    }
  }

  const setSidebarCollapsed = (collapsed: boolean) => {
    state.sidebarCollapsed = collapsed
    localStorage.setItem('sidebarCollapsed', String(collapsed))
  }

  const loadSidebarState = () => {
    const collapsed = localStorage.getItem('sidebarCollapsed')
    if (collapsed !== null) {
      state.sidebarCollapsed = collapsed === 'true'
    }
  }

  const setMenus = (menus: MenuItem[]) => {
    state.menus = menus
  }

  const toggleSidebar = () => {
    state.sidebarCollapsed = !state.sidebarCollapsed
    localStorage.setItem('sidebarCollapsed', String(state.sidebarCollapsed))
  }

  const isLoggedIn = () => {
    return localStorage.getItem('token') !== null
  }

  return {
    state,
    setUser,
    clearUser,
    loadUserFromStorage,
    setSidebarCollapsed,
    loadSidebarState,
    setMenus,
    toggleSidebar,
    isLoggedIn
  }
}

export type { UserState, MenuItem }
