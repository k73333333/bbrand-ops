<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  NLayout,
  NLayoutSider,
  NLayoutContent,
  NLayoutHeader,
  NMenu,
  NIcon,
  NBreadcrumb,
  NBreadcrumbItem,
  NButton,
  NSpace,
  useMessage
} from 'naive-ui'
import {
  LayoutDashboard,
  Users,
  Shield,
  Menu,
  BarChart3,
  LogOut,
  ChevronLeft,
  ChevronRight,
  User
} from '@vicons/ionicons5'
import { useRouter, useRoute } from 'vue-router'
import { useStore } from '@shared/store'
import { menuApi } from '@shared/api'

const router = useRouter()
const route = useRoute()
const message = useMessage()
const { state, setMenus, toggleSidebar, clearUser } = useStore()

const menuOptions = ref<{ key: string; label: string; icon: typeof LayoutDashboard; children?: { key: string; label: string }[] }[]>([])

const iconMap: Record<string, typeof LayoutDashboard> = {
  'LayoutDashboard': LayoutDashboard,
  'Users': Users,
  'Shield': Shield,
  'Menu': Menu,
  'BarChart3': BarChart3
}

const handleLogout = () => {
  clearUser()
  message.success('退出成功')
  router.push('/login')
}

const handleMenuSelect = (key: string) => {
  router.push(key)
}

onMounted(() => {
  menuApi.tree().then((res) => {
    if (res.code === 200) {
      setMenus(res.data)
      const convertMenu = (menus: { id: number; name: string; path: string; icon: string; children?: { id: number; name: string; path: string }[] }[]) => {
        return menus.map((menu) => ({
          key: menu.path,
          label: menu.name,
          icon: iconMap[menu.icon] || LayoutDashboard,
          children: menu.children ? menu.children.map((child) => ({
            key: child.path,
            label: child.name
          })) : undefined
        }))
      }
      menuOptions.value = convertMenu(res.data)
    }
  }).catch(() => {
    menuOptions.value = [
      { key: '/dashboard', label: '数据概览', icon: LayoutDashboard },
      { key: '/user', label: '用户管理', icon: Users },
      { key: '/role', label: '角色管理', icon: Shield },
      { key: '/menu', label: '菜单管理', icon: Menu },
      { key: '/stats', label: '数据统计', icon: BarChart3 },
      { key: '/distributor', label: '经销商管理', icon: Users }
    ]
  })
})
</script>

<template>
  <NLayout class="min-h-screen">
    <NLayoutSider
      :collapsed="state.sidebarCollapsed"
      class="bg-white border-r"
      show-trigger
      @collapse="toggleSidebar"
      @expand="toggleSidebar"
    >
      <div class="flex items-center h-16 px-4 border-b">
        <div class="text-lg font-bold text-primary">BBrand</div>
      </div>
      <NMenu
        :collapsed="state.sidebarCollapsed"
        :options="menuOptions"
        :value="route.path"
        mode="inline"
        @select="handleMenuSelect"
      />
    </NLayoutSider>
    
    <NLayoutContent class="bg-gray-50">
      <NLayoutHeader class="bg-white border-b h-16 px-6">
        <div class="flex items-center justify-between h-full">
          <NBreadcrumb>
            <NBreadcrumbItem>首页</NBreadcrumbItem>
            <NBreadcrumbItem>{{ route.meta.title || route.name }}</NBreadcrumbItem>
          </NBreadcrumb>
          <NSpace>
            <NButton
              text
              :icon="state.sidebarCollapsed ? ChevronRight : ChevronLeft"
              @click="toggleSidebar"
            />
            <NButton
              text
              :icon="User"
            >
              {{ state.user.username || '管理员' }}
            </NButton>
            <NButton
              text
              :icon="LogOut"
              @click="handleLogout"
            >
              退出
            </NButton>
          </NSpace>
        </div>
      </NLayoutHeader>
      
      <div class="p-6">
        <router-view />
      </div>
    </NLayoutContent>
  </NLayout>
</template>

<style>
.gray-50 {
  background-color: #f9fafb;
}
</style>
