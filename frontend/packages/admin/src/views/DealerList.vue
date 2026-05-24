<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  NTable,
  NButton,
  NSpace,
  NModal,
  NMessageProvider,
  useMessage,
  NIcon,
  NInput,
  NSelect,
  NPagination
} from 'naive-ui'
import { Add, Pencil, Trash, Store, Search } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { dealerApi } from '@shared/api'
import { getStatusText } from '@shared/utils'

const router = useRouter()
const message = useMessage()

const tableData = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const showDeleteModal = ref(false)
const deleteId = ref<number | null>(null)

const searchForm = ref({
  name: '',
  phone: '',
  status: -1
})

const columns = [
  {
    title: '经销商名称',
    key: 'name',
    width: 150
  },
  {
    title: '简称',
    key: 'short_name',
    width: 100
  },
  {
    title: '联系人',
    key: 'contact',
    width: 100
  },
  {
    title: '联系电话',
    key: 'phone',
    width: 120
  },
  {
    title: '邮箱',
    key: 'email',
    width: 150
  },
  {
    title: '级别',
    key: 'level',
    width: 80,
    render: (row: any) => {
      const levels = ['', '一级', '二级', '三级']
      return levels[row.level] || '-'
    }
  },
  {
    title: '状态',
    key: 'status',
    width: 80,
    render: (row: any) => {
      return getStatusText(row.status)
    }
  },
  {
    title: '创建时间',
    key: 'created_at',
    width: 150
  },
  {
    title: '操作',
    key: 'actions',
    width: 150,
    render: (row: any) => {
      return h(NSpace, null, {
        default: () => [
          h(NButton, { text: true, size: 'small', onClick: () => handleEdit(row.id) }, {
            default: () => h(NIcon, { component: Pencil })
          }),
          h(NButton, { text: true, size: 'small', type: 'error', onClick: () => handleDeleteConfirm(row.id) }, {
            default: () => h(NIcon, { component: Trash })
          })
        ]
      })
    }
  }
]

const fetchData = () => {
  dealerApi.list(page.value, pageSize.value, searchForm.value.name, searchForm.value.phone, searchForm.value.status).then((res) => {
    if (res.code === 200) {
      tableData.value = res.data.list
      total.value = res.data.total
    }
  })
}

const handleSearch = () => {
  page.value = 1
  fetchData()
}

const handleAdd = () => {
  router.push('/dealer/add')
}

const handleEdit = (id: number) => {
  router.push(`/dealer/edit/${id}`)
}

const handleDeleteConfirm = (id: number) => {
  deleteId.value = id
  showDeleteModal.value = true
}

const handleDelete = () => {
  if (deleteId.value) {
    dealerApi.delete(deleteId.value).then((res) => {
      if (res.code === 200) {
        message.success('删除成功')
        showDeleteModal.value = false
        fetchData()
      } else {
        message.error(res.msg)
      }
    })
  }
}

const handlePageChange = (pageNum: number) => {
  page.value = pageNum
  fetchData()
}

const handlePageSizeChange = (size: number) => {
  pageSize.value = size
  page.value = 1
  fetchData()
}

onMounted(() => {
  fetchData()
})
</script>

<template>
  <div class="page-container">
    <NMessageProvider>
      <div class="flex justify-between items-center mb-6">
        <div class="flex items-center">
          <NIcon :component="Store" class="text-blue-500" :size="24" />
          <span class="text-lg font-bold ml-2">经销商管理</span>
        </div>
        <div class="flex items-center gap-3">
          <NInput
            v-model:value="searchForm.name"
            placeholder="请输入经销商名称"
            :prefix-icon="Search"
            class="w-48"
            @keyup.enter="handleSearch"
          />
          <NInput
            v-model:value="searchForm.phone"
            placeholder="请输入联系电话"
            class="w-48"
            @keyup.enter="handleSearch"
          />
          <NSelect
            v-model:value="searchForm.status"
            :options="[
              { label: '全部', value: -1 },
              { label: '正常', value: 1 },
              { label: '禁用', value: 0 }
            ]"
            placeholder="请选择状态"
            class="w-32"
          />
          <NButton @click="handleSearch">
            <template #icon>
              <NIcon :component="Search" />
            </template>
            查询
          </NButton>
          <NButton type="primary" @click="handleAdd">
            <template #icon>
              <NIcon :component="Add" />
            </template>
            新增经销商
          </NButton>
        </div>
      </div>

      <div class="bg-white rounded-lg shadow-sm p-6">
        <NTable
          :columns="columns"
          :data="tableData"
          :pagination="false"
          class="w-full"
        />
        
        <div class="flex justify-end mt-4">
          <NPagination
            :page="page"
            :page-size="pageSize"
            :total="total"
            :page-sizes="[10, 20, 50, 100]"
            @update:page="handlePageChange"
            @update:page-size="handlePageSizeChange"
          />
        </div>
      </div>

      <NModal v-model:show="showDeleteModal" title="确认删除">
        <div class="py-4">确定要删除该经销商吗？</div>
        <template #footer>
          <NSpace>
            <NButton @click="showDeleteModal = false">取消</NButton>
            <NButton type="primary" @click="handleDelete">确定</NButton>
          </NSpace>
        </template>
      </NModal>
    </NMessageProvider>
  </div>
</template>
