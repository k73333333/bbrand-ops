<script setup lang="ts">
/**
 * @file MenuFormModal.vue
 * @description 菜单表单弹窗，支持新增和编辑模式
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NModal, NForm, NFormItem, NInput, NSelect, NSwitch, NSpace, NButton, useMessage, NInputNumber } from 'naive-ui'
import { menuApi } from '@shared/api'

const props = defineProps<{
  show: boolean
  menuId?: number | null // 如果传入 ID 则为编辑模式
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'success'): void
}>()

const message = useMessage()
const loading = ref(false)

/**
 * 弹窗显示状态的计算属性
 */
const modalShow = computed({
  get: () => props.show,
  set: (value: boolean) => emit('update:show', value)
})

/**
 * 弹窗标题
 */
const title = computed(() => (props.menuId ? '编辑菜单' : '新增菜单'))

/**
 * 创建默认表单数据
 */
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

/**
 * 获取上级菜单列表用于下拉选择
 */
const fetchParentMenus = () => {
  menuApi.list()
    .then((res) => {
      if (res.code === 200) {
        const buildOptions = (menus: any[], parentId = 0, level = 0) => {
          const result: { label: string; value: number }[] = []
          menus
            .filter((m) => m.parent_id === parentId)
            // 编辑时不能选择自己或自己的子菜单作为父级（简单处理，过滤掉当前编辑的 ID）
            .filter((m) => m.id !== props.menuId)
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
    .catch((err) => {
      console.error('***菜单上级列表接口请求失败', err)
      message.error('获取上级菜单失败')
    })
}

/**
 * 获取菜单详情用于编辑回显
 */
const fetchMenuDetail = (id: number) => {
  loading.value = true
  menuApi.info(id)
    .then((res) => {
      if (res.code === 200) {
        form.value = {
          parent_id: res.data.parent_id,
          name: res.data.name,
          path: res.data.path || '',
          component: res.data.component || '',
          icon: res.data.icon || '',
          sort: res.data.sort || 0,
          status: res.data.status,
          is_menu: res.data.is_menu,
          permission: res.data.permission || ''
        }
      } else {
        message.error(res.msg)
      }
    })
    .catch((err) => {
      console.error('***获取菜单详情接口请求失败', err)
      message.error('获取菜单详情失败')
    })
    .finally(() => {
      loading.value = false
    })
}

/**
 * 处理提交逻辑
 */
const handleSubmit = () => {
  if (!form.value.name) {
    message.error('请输入菜单名称')
    return
  }

  loading.value = true
  const apiCall = props.menuId 
    ? menuApi.update(props.menuId, form.value)
    : menuApi.create(form.value)

  apiCall
    .then((res) => {
      if (res.code === 200) {
        message.success(props.menuId ? '修改成功' : '创建成功')
        modalShow.value = false
        emit('success')
      } else {
        message.error(res.msg)
      }
    })
    .catch((err) => {
      const action = props.menuId ? '修改' : '创建'
      console.error(`***菜单${action}接口请求失败`, err)
      message.error(`${action}失败`)
    })
    .finally(() => {
      loading.value = false
    })
}

// 监听弹窗打开状态，初始化数据
watch(
  () => props.show,
  (value) => {
    if (value) {
      if (props.menuId) {
        fetchMenuDetail(props.menuId)
      } else {
        form.value = createDefaultForm()
      }
      fetchParentMenus()
    }
  }
)
</script>

<template>
  <NModal 
    v-model:show="modalShow" 
    :title="title" 
    preset="card"
    style="width: 600px"
  >
    <div class="py-2">
      <NForm 
        label-placement="left" 
        label-width="100"
        require-mark-placement="right-hanging"
      >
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
          <NInput v-model:value="form.icon" placeholder="如: Grid, People, Shield" />
        </NFormItem>

        <NFormItem label="排序">
          <NInputNumber v-model:value="form.sort" placeholder="请输入排序值" class="w-full" />
        </NFormItem>

        <NFormItem label="类型">
          <NSwitch 
            v-model:value="form.is_menu" 
            :checked-value="1" 
            :unchecked-value="0"
          >
            <template #checked>菜单</template>
            <template #unchecked>按钮</template>
          </NSwitch>
        </NFormItem>

        <NFormItem label="权限标识">
          <NInput v-model:value="form.permission" placeholder="请输入权限标识" />
        </NFormItem>

        <NFormItem label="状态">
          <NSwitch 
            v-model:value="form.status" 
            :checked-value="1" 
            :unchecked-value="0"
          >
            <template #checked>启用</template>
            <template #unchecked>禁用</template>
          </NSwitch>
        </NFormItem>
      </NForm>
    </div>

    <template #footer>
      <div class="flex justify-end gap-3">
        <NButton @click="modalShow = false">取消</NButton>
        <NButton type="primary" @click="handleSubmit" :loading="loading">确定</NButton>
      </div>
    </template>
  </NModal>
</template>
