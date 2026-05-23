<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  NCard,
  NSpace,
  NStatistic,
  NDivider,
  NIcon
} from 'naive-ui'
import { People, TrendingUp, Eye, Calendar } from '@vicons/ionicons5'
import { statsApi } from '@shared/api'

const stats = ref({
  total_users: 0,
  active_users: 0,
  total_roles: 0,
  total_menus: 0,
  today_new: 0,
  week_new: 0,
  month_new: 0,
  today_count: 0,
  week_count: 0,
  month_count: 0,
  total_product: 0,
  active_product: 0,
  presale_product: 0,
  total_sales: 0,
  total_profit: 0
})

onMounted(() => {
  statsApi.overview().then((res) => {
    if (res.code === 200) {
      stats.value = { ...stats.value, ...res.data }
    }
  })
  
  statsApi.user().then((res) => {
    if (res.code === 200) {
      stats.value = { ...stats.value, ...res.data }
    }
  })
  
  statsApi.access().then((res) => {
    if (res.code === 200) {
      stats.value = { ...stats.value, ...res.data }
    }
  })

  statsApi.product().then((res) => {
    if (res.code === 200) {
      stats.value = { ...stats.value, ...res.data }
    }
  })
})
</script>

<template>
  <NSpace vertical :size="24">
    <div class="text-lg font-bold">数据统计</div>
    
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
      <NCard hoverable class="shadow-sm">
        <NSpace vertical>
          <div class="flex items-center">
            <NIcon :component="People" class="text-blue-500" :size="24" />
            <span class="text-gray-500 ml-2">总用户数</span>
          </div>
          <NStatistic :value="stats.total_users" :suffix="''" />
        </NSpace>
      </NCard>
      
      <NCard hoverable class="shadow-sm">
        <NSpace vertical>
          <div class="flex items-center">
            <NIcon :component="TrendingUp" class="text-green-500" :size="24" />
            <span class="text-gray-500 ml-2">活跃用户</span>
          </div>
          <NStatistic :value="stats.active_users" :suffix="''" />
        </NSpace>
      </NCard>
      
      <NCard hoverable class="shadow-sm">
        <NSpace vertical>
          <div class="flex items-center">
            <NIcon :component="Calendar" class="text-purple-500" :size="24" />
            <span class="text-gray-500 ml-2">今日新增</span>
          </div>
          <NStatistic :value="stats.today_new" :suffix="''" />
        </NSpace>
      </NCard>
      
      <NCard hoverable class="shadow-sm">
        <NSpace vertical>
          <div class="flex items-center">
            <NIcon :component="Eye" class="text-orange-500" :size="24" />
            <span class="text-gray-500 ml-2">今日访问</span>
          </div>
          <NStatistic :value="stats.today_count" :suffix="''" />
        </NSpace>
      </NCard>
    </div>
    
    <div class="grid grid-cols-2 gap-4">
      <NCard>
        <div class="text-lg font-semibold mb-4">商品统计看板</div>
        <NDivider />
        <div class="grid grid-cols-3 gap-4 mt-4">
          <div class="text-center">
            <div class="text-2xl font-bold text-blue-500">{{ stats.total_product }}</div>
            <div class="text-gray-500 text-sm mt-1">总商品数</div>
          </div>
          <div class="text-center">
            <div class="text-2xl font-bold text-green-500">{{ stats.active_product }}</div>
            <div class="text-gray-500 text-sm mt-1">上架商品数</div>
          </div>
          <div class="text-center">
            <div class="text-2xl font-bold text-purple-500">{{ stats.presale_product }}</div>
            <div class="text-gray-500 text-sm mt-1">预售商品数</div>
          </div>
          <div class="text-center mt-4">
            <div class="text-2xl font-bold text-orange-500">￥{{ (stats.total_sales / 100).toFixed(2) }}</div>
            <div class="text-gray-500 text-sm mt-1">总销售额</div>
          </div>
          <div class="text-center mt-4">
            <div class="text-2xl font-bold text-red-500">￥{{ (stats.total_profit / 100).toFixed(2) }}</div>
            <div class="text-gray-500 text-sm mt-1">总利润</div>
          </div>
        </div>
      </NCard>
      
      <NCard>
        <div class="text-lg font-semibold mb-4">用户增长</div>
        <NDivider />
        <div class="grid grid-cols-3 gap-4 mt-4">
          <div class="text-center">
            <div class="text-2xl font-bold text-blue-500">{{ stats.today_new }}</div>
            <div class="text-gray-500 text-sm mt-1">今日</div>
          </div>
          <div class="text-center">
            <div class="text-2xl font-bold text-green-500">{{ stats.week_new }}</div>
            <div class="text-gray-500 text-sm mt-1">本周</div>
          </div>
          <div class="text-center">
            <div class="text-2xl font-bold text-purple-500">{{ stats.month_new }}</div>
            <div class="text-gray-500 text-sm mt-1">本月</div>
          </div>
        </div>
      </NCard>
      
      <NCard>
        <div class="text-lg font-semibold mb-4">访问统计</div>
        <NDivider />
        <div class="grid grid-cols-3 gap-4 mt-4">
          <div class="text-center">
            <div class="text-2xl font-bold text-blue-500">{{ stats.today_count }}</div>
            <div class="text-gray-500 text-sm mt-1">今日</div>
          </div>
          <div class="text-center">
            <div class="text-2xl font-bold text-green-500">{{ stats.week_count }}</div>
            <div class="text-gray-500 text-sm mt-1">本周</div>
          </div>
          <div class="text-center">
            <div class="text-2xl font-bold text-purple-500">{{ stats.month_count }}</div>
            <div class="text-gray-500 text-sm mt-1">本月</div>
          </div>
        </div>
      </NCard>
    </div>
  </NSpace>
</template>
