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
  NSelect,
  NPagination,
  NTextarea
} from 'naive-ui'
import { FileText, CheckCircle, XCircle, Eye, Search } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { dealerApi } from '@shared/api'

const router = useRouter()
const message = useMessage()

const tableData = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const showAuditModal = ref(false)
const showDetailModal = ref(false)
const currentApply = ref<any>(null)
const auditRemark = ref('')

const statusFilter = ref(-1)

const columns = [
  {
    title: '申请人',
    key: 'name',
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
    title: '公司名称',
    key: 'company_name',
    width: 150
  },
  {
    title: '申请时间',
    key: 'created_at',
    width: 150
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (row: any) => {
      const statusMap: Record<number, { text: string; color: string }> = {
        0: { text: '待审核', color: 'text-yellow-500' },
        1: { text: '已通过', color: 'text-green-500' },
        2: { text: '已拒绝', color: 'text-red-500' }
      }
      const status = statusMap[row.status] || { text: '未知', color: 'text-gray-500' }
      return h('span', { class: status.color }, status.text)
    }
  },
  {
    title: '审核人',
    key: 'audit_user',
    width: 100
  },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    render: (row: any) => {
      return h(NSpace, null, {
        default: () => [
          h(NButton, { text: true, size: 'small', onClick: () => handleDetail(row) }, {
            default: () => h(NIcon, { component: Eye })
          }),
          row.status === 0 && h(NButton, { text: true, size: 'small', type: 'success', onClick: () => handleAudit(row, 1) }, {
            default: () => h(NIcon, { component: CheckCircle })
          }),
          row.status === 0 && h(NButton, { text: true, size: 'small', type: 'error', onClick: () => handleAudit(row, 2) }, {
            default: () => h(NIcon, { component: XCircle })
          })
        ]
      })
    }
  }
]

const fetchData = () => {
  dealerApi.applyList(page.value, pageSize.value, statusFilter.value).then((res) => {
    if (res.code === 200) {
      tableData.value = res.data.list
      total.value = res.data.total
    }
  })
}

const handleDetail = (apply: any) => {
  currentApply.value = apply
  showDetailModal.value = true
}

const handleAudit = (apply: any, status: number) => {
  currentApply.value = apply
  auditRemark.value = ''
  showAuditModal.value = true
}

const handleAuditConfirm = (status: number) => {
  if (currentApply.value) {
    dealerApi.applyAudit(currentApply.value.id, { status, audit_remark: auditRemark.value }).then((res) => {
      if (res.code === 200) {
        message.success(status === 1 ? '审核通过' : '已拒绝')
        showAuditModal.value = false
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
          <NIcon :component="FileText" class="text-blue-500" :size="24" />
          <span class="text-lg font-bold ml-2">经销商申请审核</span>
        </div>
        <div class="flex items-center gap-3">
          <NSelect
            v-model:value="statusFilter"
            :options="[
              { label: '全部', value: -1 },
              { label: '待审核', value: 0 },
              { label: '已通过', value: 1 },
              { label: '已拒绝', value: 2 }
            ]"
            placeholder="请选择状态"
            class="w-40"
            @update:value="fetchData"
          />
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

      <NModal v-model:show="showDetailModal" title="申请详情" :width="500">
        <div v-if="currentApply" class="space-y-4">
          <div class="flex justify-between">
            <span class="text-gray-500">申请人</span>
            <span>{{ currentApply.name }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">联系电话</span>
            <span>{{ currentApply.phone }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">邮箱</span>
            <span>{{ currentApply.email }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">公司名称</span>
            <span>{{ currentApply.company_name }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">省份</span>
            <span>{{ currentApply.province }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">城市</span>
            <span>{{ currentApply.city }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">区县</span>
            <span>{{ currentApply.district }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">详细地址</span>
            <span>{{ currentApply.address }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">营业执照</span>
            <span>{{ currentApply.business_license || '-' }}</span>
          </div>
          <div class="flex flex-col">
            <span class="text-gray-500 mb-2">备注说明</span>
            <p class="text-gray-800">{{ currentApply.remark || '-' }}</p>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">申请时间</span>
            <span>{{ currentApply.created_at }}</span>
          </div>
        </div>
        <template #footer>
          <NSpace>
            <NButton @click="showDetailModal = false">关闭</NButton>
          </NSpace>
        </template>
      </NModal>

      <NModal v-model:show="showAuditModal" title="审核申请" :width="450">
        <div class="space-y-4">
          <div class="flex justify-between">
            <span class="text-gray-500">申请人</span>
            <span>{{ currentApply?.name }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">联系电话</span>
            <span>{{ currentApply?.phone }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-gray-500">公司名称</span>
            <span>{{ currentApply?.company_name }}</span>
          </div>
          <div>
            <span class="text-gray-500 block mb-2">审核备注</span>
            <NTextarea v-model:value="auditRemark" placeholder="请输入审核备注（可选）" :rows="3" class="w-full" />
          </div>
        </div>
        <template #footer>
          <NSpace>
            <NButton @click="showAuditModal = false">取消</NButton>
            <NButton type="primary" @click="handleAuditConfirm(1)">通过</NButton>
            <NButton type="error" @click="handleAuditConfirm(2)">拒绝</NButton>
          </NSpace>
        </template>
      </NModal>
    </NMessageProvider>
  </div>
</template>
