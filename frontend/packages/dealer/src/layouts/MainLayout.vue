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
  User,
  LogOut,
  ChevronLeft,
  ChevronRight,
  Store
} from '@vicons/ionicons5'
import { useRouter, useRoute } from 'vue-router'
import { useStore } from '@shared/store'

const router = useRouter()
const route = useRoute()
const message = useMessage()
const { state, toggleSidebar, clearUser } = useStore()

const menuOptions = ref([
  { key: '/dashboard', label: '数据概览', icon: LayoutDashboard },
  { key: '/profile', label: '个人中心', icon: User }
])

const handleLogout = () => {
  clearUser()
  message.success('退出成功')
  router.push('/login')
}

const handleMenuSelect = (key: string) => {
  router.push(key)
}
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
        <div class="flex items-center">
          <NIcon :component="Store" class="text-orange-500" :size="24" />
          <span class="text-lg font-bold text-gray-800 ml-2">经销商</span>
        </div>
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
              {{ state.user.username || '经销商' }}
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
