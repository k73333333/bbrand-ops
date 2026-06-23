<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  NTable,
  NButton,
  NInput,
  NSpace,
  NModal,
  NMessageProvider,
  useMessage,
  NIcon
} from 'naive-ui'
import { Add, Search, Pencil, Trash, User } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { userApi } from '@shared/api'
import { formatDate, getStatusText } from '@shared/utils'

const router = useRouter()
const message = useMessage()

const searchKeyword = ref('')
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const users = ref<{ id: number; username: string; email: string; phone: string; role_name: string; status: number; created_at: string }[]>([])
const showDeleteModal = ref(false)
const deleteId = ref<number | null>(null)

const columns = [
  { title: 'ID', key: 'id', width: 80 },
  { title: '用户名', key: 'username' },
  { title: '邮箱', key: 'email' },
  { title: '手机号', key: 'phone' },
  { title: '角色', key: 'role_name' },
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

const fetchUsers = () => {
  userApi.list(page.value, pageSize.value, searchKeyword.value).then((res) => {
    if (res.code === 200) {
      users.value = res.data.list
      total.value = res.data.total
    }
  })
}

const handleSearch = () => {
  page.value = 1
  fetchUsers()
}

const handleEdit = (id: number) => {
  router.push(`/user/edit/${id}`)
}

const handleDeleteConfirm = (id: number) => {
  deleteId.value = id
  showDeleteModal.value = true
}

const handleDelete = () => {
  if (deleteId.value) {
    userApi.delete(deleteId.value).then((res) => {
      if (res.code === 200) {
        message.success('删除成功')
        showDeleteModal.value = false
        fetchUsers()
      } else {
        message.error(res.msg)
      }
    })
  }
}

onMounted(() => {
  fetchUsers()
})
</script>

<template>
  <NMessageProvider>
    <div class="flex justify-between items-center mb-6">
      <div class="flex items-center">
        <NIcon :component="User" class="text-blue-500" :size="24" />
        <span class="text-lg font-bold ml-2">用户管理</span>
      </div>
      <NButton type="primary" @click="router.push('/user/add')">
        <template #icon>
          <NIcon :component="Add" />
        </template>
        新增用户
      </NButton>
    </div>
    
    <div class="bg-white rounded-lg shadow-sm p-4 mb-4">
      <NInput
        v-model:value="searchKeyword"
        placeholder="搜索用户名..."
        :prefix-icon="Search"
        @keyup.enter="handleSearch"
      />
    </div>
    
    <NTable
      :columns="columns"
      :data="users"
      :pagination="{ page: page, pageSize: pageSize, total: total, onChange: (p: number) => { page = p; fetchUsers() } }"
      class="bg-white rounded-lg shadow-sm"
    />
    
    <NModal v-model:show="showDeleteModal" title="确认删除">
      <div class="py-4">确定要删除该用户吗？</div>
      <template #footer>
        <NSpace>
          <NButton @click="showDeleteModal = false">取消</NButton>
          <NButton type="primary" @click="handleDelete">确定</NButton>
        </NSpace>
      </template>
    </NModal>
  </NMessageProvider>
</template>
