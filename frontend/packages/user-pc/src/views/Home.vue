<script setup lang="ts">
import { ref } from 'vue'
import { NCard, NSpace, NButton, NIcon } from 'naive-ui'
import { Home, Person, ShoppingCart, Heart } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { useStore } from '@shared/store'

const router = useRouter()
const { isLoggedIn, state } = useStore()

const features = [
  { icon: ShoppingCart, title: '购物商城', desc: '浏览和购买商品' },
  { icon: Heart, title: '我的收藏', desc: '收藏喜欢的商品' },
  { icon: Person, title: '个人中心', desc: '管理个人信息' }
]

const handleLogin = () => {
  router.push('/login')
}

const handleProfile = () => {
  router.push('/profile')
}
</script>

<template>
  <div class="min-h-screen bg-gradient-to-br from-blue-50 to-purple-50">
    <nav class="bg-white shadow-sm sticky top-0 z-50">
      <div class="max-w-6xl mx-auto px-6 h-16 flex items-center justify-between">
        <div class="flex items-center">
          <NIcon :component="Home" class="text-blue-500" :size="28" />
          <span class="text-xl font-bold text-gray-800 ml-2">BBrand</span>
        </div>
        <div class="flex items-center space-x-4">
          <span v-if="isLoggedIn()" class="text-gray-600">欢迎, {{ state.user.username }}</span>
          <NButton v-if="isLoggedIn()" type="primary" @click="handleProfile">
            个人中心
          </NButton>
          <NButton v-else type="primary" @click="handleLogin">
            登录
          </NButton>
        </div>
      </div>
    </nav>
    
    <div class="max-w-6xl mx-auto px-6 py-12">
      <div class="text-center mb-12">
        <h1 class="text-4xl font-bold text-gray-800 mb-4">欢迎来到 BBrand</h1>
        <p class="text-gray-600 text-lg">探索我们的产品，开启您的购物之旅</p>
      </div>
      
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <NCard 
          v-for="(feature, index) in features" 
          :key="index" 
          hoverable 
          class="text-center p-6 cursor-pointer"
          @click="feature.title === '个人中心' ? handleProfile() : handleLogin()"
        >
          <NIcon :component="feature.icon" class="text-blue-500 mx-auto mb-4" :size="48" />
          <h3 class="text-xl font-semibold text-gray-800 mb-2">{{ feature.title }}</h3>
          <p class="text-gray-500">{{ feature.desc }}</p>
        </NCard>
      </div>
      
      <NCard class="mt-12 p-8 text-center">
        <h2 class="text-2xl font-bold text-gray-800 mb-4">新用户注册</h2>
        <p class="text-gray-600 mb-6">立即注册，享受专属优惠</p>
        <NButton type="primary" size="large" @click="router.push('/register')">
          立即注册
        </NButton>
      </NCard>
    </div>
  </div>
</template>

<style>
.bg-gradient-to-br {
  background: linear-gradient(135deg, #eff6ff 0%, #faf5ff 100%);
}
</style>
