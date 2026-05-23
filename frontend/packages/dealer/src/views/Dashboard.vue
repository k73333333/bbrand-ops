<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  NCard,
  NSpace,
  NStatistic,
  NDivider,
  NIcon
} from 'naive-ui'
import { People, TrendingUp, Storefront, Package } from '@vicons/ionicons5'
import { statsApi } from '@shared/api'

const stats = ref({
  total_users: 0,
  active_users: 0,
  total_roles: 0,
  total_menus: 0,
  today_new: 0,
  week_new: 0,
  month_new: 0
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
})
</script>

<template>
  <NSpace vertical :size="24">
    <div class="flex items-center">
      <NIcon :component="Storefront" class="text-orange-500" :size="24" />
      <span class="text-lg font-bold ml-2">经销商数据概览</span>
    </div>
    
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
            <NIcon :component="Package" class="text-purple-500" :size="24" />
            <span class="text-gray-500 ml-2">角色数</span>
          </div>
          <NStatistic :value="stats.total_roles" :suffix="''" />
        </NSpace>
      </NCard>
      
      <NCard hoverable class="shadow-sm">
        <NSpace vertical>
          <div class="flex items-center">
            <NIcon :component="Storefront" class="text-orange-500" :size="24" />
            <span class="text-gray-500 ml-2">今日新增</span>
          </div>
          <NStatistic :value="stats.today_new" :suffix="''" />
        </NSpace>
      </NCard>
    </div>
    
    <NCard>
      <div class="text-lg font-semibold mb-4">用户增长统计</div>
      <NDivider />
      <div class="grid grid-cols-3 gap-8 mt-4">
        <div class="text-center">
          <div class="text-3xl font-bold text-blue-500">{{ stats.today_new }}</div>
          <div class="text-gray-500 text-sm mt-2">今日新增</div>
        </div>
        <div class="text-center">
          <div class="text-3xl font-bold text-green-500">{{ stats.week_new }}</div>
          <div class="text-gray-500 text-sm mt-2">本周新增</div>
        </div>
        <div class="text-center">
          <div class="text-3xl font-bold text-purple-500">{{ stats.month_new }}</div>
          <div class="text-gray-500 text-sm mt-2">本月新增</div>
        </div>
      </div>
    </NCard>
  </NSpace>
</template>
