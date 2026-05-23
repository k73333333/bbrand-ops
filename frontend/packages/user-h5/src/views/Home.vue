<script setup lang="ts">
import { ref } from 'vue'
import { NButton, NIcon, NCard, NSpace } from 'naive-ui'
import { Home, Person, ShoppingCart, Heart, Menu } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { useStore } from '@shared/store'

const router = useRouter()
const { isLoggedIn, state } = useStore()

const features = [
  { icon: ShoppingCart, title: '购物商城', desc: '浏览和购买商品' },
  { icon: Heart, title: '我的收藏', desc: '收藏喜欢的商品' },
  { icon: Person, title: '个人中心', desc: '管理个人信息' }
]

const navItems = [
  { icon: Home, path: '/', label: '首页' },
  { icon: ShoppingCart, path: '/', label: '商城' },
  { icon: Heart, path: '/', label: '收藏' },
  { icon: Person, path: '/profile', label: '我的' }
]

const handleLogin = () => {
  router.push('/login')
}

const handleNavClick = (path: string) => {
  if (path === '/profile' && !isLoggedIn()) {
    router.push('/login')
  } else {
    router.push(path)
  }
}
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <header class="bg-blue-500 text-white px-4 py-3">
      <div class="flex items-center justify-between">
        <div class="flex items-center">
          <NIcon :component="Home" :size="28" />
          <span class="text-xl font-bold ml-2">BBrand</span>
        </div>
        <NButton 
          v-if="!isLoggedIn()" 
          text 
          class="text-white"
          @click="handleLogin"
        >
          登录
        </NButton>
        <span v-else class="text-sm">{{ state.user.username }}</span>
      </div>
    </header>
    
    <div class="px-4 py-6">
      <div class="bg-gradient-to-r from-blue-500 to-purple-600 rounded-2xl p-6 text-white mb-6">
        <h1 class="text-2xl font-bold mb-2">欢迎来到 BBrand</h1>
        <p class="text-blue-100">探索我们的产品，开启您的购物之旅</p>
      </div>
      
      <div class="grid grid-cols-3 gap-4 mb-6">
        <NCard 
          v-for="(feature, index) in features" 
          :key="index" 
          hoverable 
          class="text-center p-4"
          @click="feature.title === '个人中心' ? handleNavClick('/profile') : handleLogin()"
        >
          <NIcon :component="feature.icon" class="text-blue-500 mx-auto mb-2" :size="32" />
          <h3 class="font-semibold text-gray-800">{{ feature.title }}</h3>
          <p class="text-gray-500 text-xs">{{ feature.desc }}</p>
        </NCard>
      </div>
      
      <NCard class="p-4">
        <h2 class="font-bold text-lg mb-4">新用户注册</h2>
        <p class="text-gray-500 mb-4">立即注册，享受专属优惠</p>
        <NButton type="primary" block @click="router.push('/register')">
          立即注册
        </NButton>
      </NCard>
    </div>
    
    <nav class="fixed bottom-0 left-0 right-0 bg-white border-t px-2 py-2">
      <div class="flex justify-around">
        <div 
          v-for="item in navItems" 
          :key="item.path"
          class="flex flex-col items-center py-2 flex-1 cursor-pointer"
          @click="handleNavClick(item.path)"
        >
          <NIcon :component="item.icon" :size="24" />
          <span class="text-xs mt-1">{{ item.label }}</span>
        </div>
      </div>
    </nav>
  </div>
</template>
