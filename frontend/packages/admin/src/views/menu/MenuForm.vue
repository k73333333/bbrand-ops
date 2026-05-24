<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import {
  NForm,
  NFormItem,
  NInput,
  NSelect,
  NSwitch,
  NButton,
  NSpace,
  useMessage,
  NIcon
} from 'naive-ui'
import { ArrowBack, Save } from '@vicons/ionicons5'
import { useRouter, useRoute } from 'vue-router'
import { menuApi } from '@shared/api'

const router = useRouter()
const route = useRoute()
const message = useMessage()

const isEdit = computed(() => !!route.params.id)
const title = computed(() => isEdit.value ? '编辑菜单' : '新增菜单')

const form = ref({
  parent_id: 0,
  name: '',
  path: '',
  component: '',
  icon: '',
  sort: 0,
  status: 1,
  is_menu: 1,
  permission: ''
})

const parentMenus = ref<{ label: string; value: number }[]>([{ label: '顶级菜单', value: 0 }])

const handleSubmit = () => {
  if (!form.value.name) {
    message.error('请输入菜单名称')
    return
  }

  const data = {
    parent_id: form.value.parent_id,
    name: form.value.name,
    path: form.value.path,
    component: form.value.component,
    icon: form.value.icon,
    sort: form.value.sort,
    status: form.value.status,
    is_menu: form.value.is_menu,
    permission: form.value.permission
  }

  if (isEdit.value) {
    menuApi.update(Number(route.params.id), data).then((res) => {
      if (res.code === 200) {
        message.success('更新成功')
        router.push('/menu')
      } else {
        message.error(res.msg)
      }
    })
  } else {
    menuApi.create(data).then((res) => {
      if (res.code === 200) {
        message.success('创建成功')
        router.push('/menu')
      } else {
        message.error(res.msg)
      }
    })
  }
}

onMounted(() => {
  menuApi.list().then((res) => {
    if (res.code === 200) {
      const buildOptions = (menus: { id: number; name: string; parent_id: number }[], level = 0, prefix = '') => {
        const result: { label: string; value: number }[] = []
        const filtered = menus.filter((m) => m.parent_id === (level === 0 ? 0 : parseInt(prefix.split('-').pop() || '0')))
        
        filtered.forEach((menu) => {
          const label = level > 0 ? `${'  '.repeat(level - 1)}└ ${menu.name}` : menu.name
          result.push({ label, value: menu.id })
          const children = menus.filter((m) => m.parent_id === menu.id)
          if (children.length > 0) {
            result.push(...buildOptions(menus, level + 1, `${prefix}-${menu.id}`))
          }
        })
        return result
      }
      parentMenus.value = [{ label: '顶级菜单', value: 0 }, ...buildOptions(res.data)]
    }
  })

  if (isEdit.value) {
    menuApi.info(Number(route.params.id)).then((res) => {
      if (res.code === 200) {
        const menu = res.data
        form.value = {
          parent_id: menu.parent_id,
          name: menu.name,
          path: menu.path,
          component: menu.component,
          icon: menu.icon,
          sort: menu.sort,
          status: menu.status,
          is_menu: menu.is_menu,
          permission: menu.permission
        }
      }
    })
  }
})
</script>

<template>
  <div class="bg-white rounded-lg shadow-sm p-6">
    <div class="flex items-center mb-6">
      <NButton text @click="router.push('/menu')">
        <NIcon :component="ArrowBack" />
      </NButton>
      <span class="text-lg font-bold ml-2">{{ title }}</span>
    </div>
    
    <NForm>
      <NFormItem label="上级菜单">
        <NSelect
          v-model:value="form.parent_id"
          :options="parentMenus"
          placeholder="请选择上级菜单"
        />
      </NFormItem>
      
      <NFormItem label="菜单名称" required>
        <NInput v-model:value="form.name" placeholder="请输入菜单名称" />
      </NFormItem>
      
      <NFormItem label="路由路径">
        <NInput v-model:value="form.path" placeholder="请输入路由路径" />
      </NFormItem>
      
      <NFormItem label="组件路径">
        <NInput v-model:value="form.component" placeholder="请输入组件路径" />
      </NFormItem>
      
      <NFormItem label="图标名称">
        <NInput v-model:value="form.icon" placeholder="如: LayoutDashboard" />
      </NFormItem>
      
      <NFormItem label="排序">
        <NInput v-model:value="form.sort" type="number" placeholder="请输入排序值" />
      </NFormItem>
      
      <NFormItem label="是否菜单">
        <NSwitch v-model:value="form.is_menu" :checked-value="1" :unchecked-value="0" />
      </NFormItem>
      
      <NFormItem label="权限标识">
        <NInput v-model:value="form.permission" placeholder="请输入权限标识" />
      </NFormItem>
      
      <NFormItem label="状态">
        <NSwitch v-model:value="form.status" :checked-value="1" :unchecked-value="0" />
      </NFormItem>
      
      <NSpace class="mt-6">
        <NButton type="primary" @click="handleSubmit">
          <NIcon :component="Save" />
          保存
        </NButton>
        <NButton @click="router.push('/menu')">取消</NButton>
      </NSpace>
    </NForm>
  </div>
</template>
