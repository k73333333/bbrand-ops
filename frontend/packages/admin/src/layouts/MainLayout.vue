<script setup lang="ts">
/**
 * @file MainLayout.vue
 * @description 主布局组件，负责整体页面的骨架、侧边栏导航、顶部面包屑及用户信息展示
 */
import { ref, onMounted, h } from 'vue'
import type { Component } from 'vue'
import {
  NLayout,
  NLayoutSider,
  NLayoutContent,
  NLayoutHeader,
  NMenu,
  NIcon,
  NBreadcrumb,
  NBreadcrumbItem,
  useMessage,
  NAvatar,
  NDropdown
} from 'naive-ui'
import {
  Grid,
  People,
  Shield,
  Menu as MenuIcon,
  BarChart,
  LogOut,
  Person
} from '@vicons/ionicons5'
import { useRouter, useRoute } from 'vue-router'
import { useStore } from '@shared/store'
import { menuApi } from '@shared/api'

const router = useRouter()
const route = useRoute()
const message = useMessage()
const { state, setMenus, toggleSidebar, clearUser } = useStore()

/**
 * 渲染图标的辅助函数
 * @param icon 图标组件
 * @returns 返回 NIcon 包裹的 VNode
 */
const renderIcon = (icon: Component) => {
  return () => h(NIcon, null, { default: () => h(icon) })
}

// 菜单选项响应式数据
const menuOptions = ref<any[]>([])

// 图标映射表，将接口返回的字符串映射为具体的图标组件
const iconMap: Record<string, Component> = {
  'Grid': Grid,
  'People': People,
  'Shield': Shield,
  'Menu': MenuIcon,
  'BarChart': BarChart
}

/**
 * 处理退出登录，清除本地用户状态并跳转至登录页
 */
const handleLogout = () => {
  clearUser()
  message.success('退出成功')
  router.push('/login')
}

/**
 * 处理左侧菜单选择，进行路由跳转
 * @param key 路由路径
 */
const handleMenuSelect = (key: string) => {
  router.push(key)
}

/**
 * 用户下拉菜单的配置选项
 */
const userOptions = [
  {
    label: '退出系统',
    key: 'logout',
    icon: renderIcon(LogOut)
  }
]

/**
 * 处理用户下拉菜单点击事件
 * @param key 菜单项唯一标识
 */
const handleUserSelect = (key: string) => {
  if (key === 'logout') {
    handleLogout()
  }
}

/**
 * 页面挂载时，获取菜单树形数据并组装给 NMenu 组件
 */
onMounted(() => {
  menuApi.tree().then((res) => {
    if (res.code === 200) {
      setMenus(res.data)
      // 转换接口数据为 NMenu 可用的嵌套数据格式
      const convertMenu = (menus: any[]) => {
        return menus.map((menu) => ({
          key: menu.path,
          label: menu.name,
          icon: renderIcon(iconMap[menu.icon] || Grid),
          children: menu.children ? menu.children.map((child: any) => ({
            key: child.path,
            label: child.name
          })) : undefined
        }))
      }
      menuOptions.value = convertMenu(res.data)
    }
  }).catch((err) => {
    console.warn('***获取菜单树形数据失败', err)
    // 接口异常时的兜底菜单数据
    menuOptions.value = [
      { key: '/dashboard', label: '数据概览', icon: renderIcon(Grid) },
      { key: '/user', label: '用户管理', icon: renderIcon(People) },
      { key: '/role', label: '角色管理', icon: renderIcon(Shield) },
      { key: '/menu', label: '菜单管理', icon: renderIcon(MenuIcon) },
      { key: '/stats', label: '数据统计', icon: renderIcon(BarChart) },
      { key: '/distributor', label: '经销商管理', icon: renderIcon(People) }
    ]
  })
})
</script>

<template>
  <!-- 外层布局：必须添加 has-sider 属性以支持侧边栏的左右布局 -->
  <NLayout class="min-h-screen w-full bg-slate-50" has-sider>
    
    <!-- 左侧区域：侧边栏菜单，增加轻微阴影与更好的层级 -->
    <NLayoutSider
      :collapsed="state.sidebarCollapsed"
      collapse-mode="width"
      :width="220"
      :collapsed-width="64"
      class="bg-white shadow-[2px_0_8px_rgba(0,0,0,0.04)] z-20"
      show-trigger
      @collapse="toggleSidebar"
      @expand="toggleSidebar"
    >
      <!-- Logo 区域：使用渐变文字增加现代感 -->
      <div class="flex items-center justify-center h-16 px-4 border-b border-gray-100/50">
        <div 
          class="text-xl font-black bg-clip-text text-transparent bg-gradient-to-r from-blue-600 to-indigo-500 overflow-hidden text-ellipsis whitespace-nowrap"
          :class="{ 'text-sm': state.sidebarCollapsed }"
        >
          BBrand
        </div>
      </div>
      
      <!-- 侧边导航菜单 -->
      <NMenu
        :collapsed="state.sidebarCollapsed"
        :options="menuOptions"
        :value="route.path"
        mode="inline"
        class="mt-2 font-medium"
        @select="handleMenuSelect"
      />
    </NLayoutSider>
    
    <!-- 右侧区域：使用 NLayout 进行上下结构的垂直布局 -->
    <NLayout class="bg-slate-50 min-h-screen">
      
      <!-- 顶部 Header：增加毛玻璃效果、阴影及悬浮用户菜单 -->
      <NLayoutHeader class="bg-white/80 backdrop-blur-md border-b border-gray-100 shadow-sm h-16 px-6 sticky top-0 z-10">
        <div class="flex items-center justify-between h-full">
          <!-- 左侧：面包屑 -->
          <NBreadcrumb class="font-medium text-gray-600">
            <NBreadcrumbItem>首页</NBreadcrumbItem>
            <NBreadcrumbItem>{{ route.meta.title || route.name }}</NBreadcrumbItem>
          </NBreadcrumb>
          
          <!-- 右侧：用户信息与操作 -->
          <div class="flex items-center gap-4">
            <NDropdown :options="userOptions" @select="handleUserSelect" placement="bottom-end">
              <div class="flex items-center gap-2 cursor-pointer hover:bg-gray-100/80 p-1.5 pr-3 rounded-full transition-colors">
                <NAvatar round size="small" class="bg-gradient-to-br from-blue-500 to-indigo-500 text-white shadow-sm">
                  <NIcon><Person /></NIcon>
                </NAvatar>
                <span class="text-sm font-semibold text-gray-700">
                  {{ state.user.username || '管理员' }}
                </span>
              </div>
            </NDropdown>
          </div>
        </div>
      </NLayoutHeader>
      
      <!-- 主体内容区：添加页面切换的淡入淡出动画 -->
      <NLayoutContent class="bg-slate-50 p-6">
        <router-view v-slot="{ Component }">
          <transition name="fade-slide" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </NLayoutContent>
    </NLayout>
    
  </NLayout>
</template>

<style scoped>
/* 页面切换动画 */
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.fade-slide-enter-from {
  opacity: 0;
  transform: translateY(10px);
}
.fade-slide-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>
