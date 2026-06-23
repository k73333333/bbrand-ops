<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  NTable,
  NButton,
  NSpace,
  NModal,
  NMessageProvider,
  useMessage,
  NIcon
} from 'naive-ui'
import { Add, Pencil, Trash, Shield } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { roleApi } from '@shared/api'
import { formatDate, getStatusText } from '@shared/utils'

const router = useRouter()
const message = useMessage()

const roles = ref<{ id: number; name: string; description: string; status: number; created_at: string }[]>([])
const showDeleteModal = ref(false)
const deleteId = ref<number | null>(null)

const columns = [
  { title: 'ID', key: 'id', width: 80 },
  { title: '角色名称', key: 'name' },
  { title: '描述', key: 'description' },
  { title: '状态', key: 'status', render: (row: { status: number }) => getStatusText(row.status) },
  { title: '创建时间', key: 'created_at', render: (row: { created_at: string }) => formatDate(row.created_at) },
  { 
    title: '操作', 
    key: 'actions', 
    render: (row: { id: number }) => (
      <NSpace>
        <NButton text={true} size="small" @click="handleEdit(row.id)">
          <NIcon :component="Pencil" />
        </NButton>
        <NButton text={true} size="small" type="error" @click="handleDeleteConfirm(row.id)">
          <NIcon :component="Trash" />
        </NButton>
      </NSpace>
    )
  }
]

const fetchRoles = () => {
  roleApi.list().then((res) => {
    if (res.code === 200) {
      roles.value = res.data
    }
  })
}

const handleEdit = (id: number) => {
  router.push(`/role/edit/${id}`)
}

const handleDeleteConfirm = (id: number) => {
  deleteId.value = id
  showDeleteModal.value = true
}

const handleDelete = () => {
  if (deleteId.value) {
    roleApi.delete(deleteId.value).then((res) => {
      if (res.code === 200) {
        message.success('删除成功')
        showDeleteModal.value = false
        fetchRoles()
      } else {
        message.error(res.msg)
      }
    })
  }
}

onMounted(() => {
  fetchRoles()
})
</script>

<template>
  <NMessageProvider>
    <div class="flex justify-between items-center mb-6">
      <div class="flex items-center">
        <NIcon :component="Shield" class="text-blue-500" :size="24" />
        <span class="text-lg font-bold ml-2">角色管理</span>
      </div>
      <NButton type="primary" @click="router.push('/role/add')">
        <template #icon>
          <NIcon :component="Add" />
        </template>
        新增角色
      </NButton>
    </div>
    
    <NTable
      :columns="columns"
      :data="roles"
      class="bg-white rounded-lg shadow-sm"
    />
    
    <NModal v-model:show="showDeleteModal" title="确认删除">
      <div class="py-4">确定要删除该角色吗？</div>
      <template #footer>
        <NSpace>
          <NButton @click="showDeleteModal = false">取消</NButton>
          <NButton type="primary" @click="handleDelete">确定</NButton>
        </NSpace>
      </template>
    </NModal>
  </NMessageProvider>
</template>
