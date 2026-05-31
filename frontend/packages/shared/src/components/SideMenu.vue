<script setup lang="ts">
import { ref, onMounted, h, watch } from 'vue'
import type { Component } from 'vue'
import { NMenu, NIcon } from 'naive-ui'
import {
  Grid,
  People,
  Shield,
  Menu as MenuIcon,
  BarChart,
  Person,
  Cart,
  Settings,
  Storefront
} from '@vicons/ionicons5'
import { useRouter, useRoute } from 'vue-router'
import { useStore } from '../store'
import { menuApi } from '../api'

const props = defineProps<{
  collapsed?: boolean
}>()

const router = useRouter()
const route = useRoute()
const { state, setMenus } = useStore()

const menuOptions = ref<any[]>([])

/**
 * 图标映射表
 */
const iconMap: Record<string, Component> = {
  'Grid': Grid,
  'People': People,
  'Shield': Shield,
  'Menu': MenuIcon,
  'BarChart': BarChart,
  'Person': Person,
  'Cart': Cart,
  'Settings': Settings,
  'Storefront': Storefront
}

/**
 * 渲染图标
 */
const renderIcon = (icon: Component) => {
  return () => h(NIcon, null, { default: () => h(icon) })
}

/**
 * 转换菜单数据
 */
const convertMenu = (menus: any[]) => {
  return menus.map((menu) => ({
    key: menu.path,
    label: menu.name,
    icon: renderIcon(iconMap[menu.icon] || Grid),
    children: menu.children && menu.children.length > 0 ? convertMenu(menu.children) : undefined
  }))
}

/**
 * 加载菜单数据
 */
const loadMenus = () => {
  menuApi.tree().then((res) => {
    if (res.code === 200) {
      setMenus(res.data)
      menuOptions.value = convertMenu(res.data)
    }
  }).catch((err) => {
    console.warn('***获取菜单树形数据失败', err)
    // 兜底菜单逻辑可根据需要在此添加
  })
}

const handleMenuSelect = (key: string) => {
  router.push(key)
}

onMounted(() => {
  loadMenus()
})

// 监听路由变化，确保菜单选中状态同步
const activeKey = ref(route.path)
watch(() => route.path, (path) => {
  activeKey.value = path
})
</script>

<template>
  <NMenu
    :collapsed="collapsed"
    :options="menuOptions"
    :value="activeKey"
    mode="inline"
    class="mt-2 font-medium"
    @select="handleMenuSelect"
  />
</template>
