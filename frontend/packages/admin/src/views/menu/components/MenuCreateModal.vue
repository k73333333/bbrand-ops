<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { NModal, NForm, NFormItem, NInput, NSelect, NSwitch, NSpace, NButton, useMessage } from 'naive-ui'
import { menuApi } from '@shared/api'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'created'): void
}>()

const message = useMessage()

const modalShow = computed({
  get: () => props.show,
  set: (value: boolean) => emit('update:show', value)
})

const createDefaultForm = () => ({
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

const form = ref(createDefaultForm())
const parentMenus = ref<{ label: string; value: number }[]>([{ label: '顶级菜单', value: 0 }])

const fetchParentMenus = () => {
  menuApi.list()
    .then((res) => {
      if (res.code === 200) {
        const buildOptions = (menus: { id: number; name: string; parent_id: number }[], parentId = 0, level = 0) => {
          const result: { label: string; value: number }[] = []
          menus
            .filter((m) => m.parent_id === parentId)
            .forEach((menu) => {
              const label = level > 0 ? `${'  '.repeat(level - 1)}└ ${menu.name}` : menu.name
              result.push({ label, value: menu.id })
              result.push(...buildOptions(menus, menu.id, level + 1))
            })
          return result
        }

        parentMenus.value = [{ label: '顶级菜单', value: 0 }, ...buildOptions(res.data || [])]
      } else {
        message.error(res.msg)
      }
    })
    .catch(() => {
      console.error('***菜单上级列表接口请求失败')
      message.error('获取上级菜单失败')
    })
}

const handleCreate = () => {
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

  menuApi.create(data)
    .then((res) => {
      if (res.code === 200) {
        message.success('创建成功')
        modalShow.value = false
        emit('created')
      } else {
        message.error(res.msg)
      }
    })
    .catch(() => {
      console.error('***菜单创建接口请求失败')
      message.error('创建失败')
    })
}

watch(
  () => props.show,
  (value) => {
    if (value) {
      form.value = createDefaultForm()
      fetchParentMenus()
    }
  }
)

onMounted(() => {
  if (props.show) {
    fetchParentMenus()
  }
})
</script>

<template>
  <NModal v-model:show="modalShow" title="新增菜单">
    <div class="py-4">
      <NForm>
        <NFormItem label="上级菜单">
          <NSelect v-model:value="form.parent_id" :options="parentMenus" placeholder="请选择上级菜单" />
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
      </NForm>
    </div>

    <template #footer>
      <NSpace>
        <NButton @click="modalShow = false">取消</NButton>
        <NButton type="primary" @click="handleCreate">确定</NButton>
      </NSpace>
    </template>
  </NModal>
</template>
