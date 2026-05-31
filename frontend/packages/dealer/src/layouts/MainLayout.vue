<!--
 * @Author: fukaidong qiji777@yeah.net
 * @Date: 2026-05-15
 * @LastEditors: fukaidong qiji777@yeah.net
 * @LastEditTime: 2026-05-26
 * @Description: .
-->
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
  Grid,
  Person,
  LogOut,
  ChevronBack,
  ChevronForward,
  Storefront
} from '@vicons/ionicons5'
import { useRouter, useRoute } from 'vue-router'
import { useStore, SideMenu } from '@shared'

const router = useRouter()
const route = useRoute()
const message = useMessage()
const { state, toggleSidebar, clearUser } = useStore()

const handleLogout = () => {
  clearUser()
  message.success('退出成功')
  router.push('/login')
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
          <NIcon :component="Storefront" class="text-orange-500" :size="24" />
          <span class="text-lg font-bold text-gray-800 ml-2">BBrand 经销商</span>
        </div>
      </div>
      <SideMenu :collapsed="state.sidebarCollapsed" />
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
              :icon="state.sidebarCollapsed ? ChevronForward : ChevronBack"
              @click="toggleSidebar"
            />
            <NButton
              text
              :icon="Person"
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
