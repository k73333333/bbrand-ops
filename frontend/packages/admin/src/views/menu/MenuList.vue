<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import {
  NTree,
  NButton,
  NSpace,
  NModal,
  NInput,
  NMessageProvider,
  useMessage,
  NIcon
} from 'naive-ui'
import { Add, Pencil, Trash, Menu, Search } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { menuApi } from '@shared/api'
import { getStatusText } from '@shared/utils'
import MenuCreateModal from './components/MenuCreateModal.vue'

const router = useRouter()
const message = useMessage()

const treeData = ref<{ key: string; label: string; children?: { key: string; label: string }[] }[]>([])
const showDeleteModal = ref(false)
const deleteId = ref<number | null>(null)
const searchKeyword = ref('')
const showAddModal = ref(false)

const fetchMenus = () => {
  menuApi.tree(searchKeyword.value)
    .then((res) => {
      if (res.code === 200) {
        const convertTree = (menus: { id: number; name: string; children?: { id: number; name: string }[] }[]): { key: string; label: string; children?: { key: string; label: string }[] }[] => {
          if (!menus) return []
          return menus.map((menu) => ({
            key: String(menu.id),
            label: `${menu.name} (${getStatusText(menu.status)})`,
            children: menu.children ? convertTree(menu.children) : undefined
          }))
        }
        treeData.value = convertTree(res.data || [])
      } else {
        message.error(res.msg)
      }
    })
    .catch(() => {
      console.error('***菜单树接口请求失败')
      message.error('获取菜单列表失败')
    })
}

const handleAdd = () => {
  showAddModal.value = true
}

const handleEdit = (key: string) => {
  router.push(`/menu/edit/${key}`)
}

const handleDeleteConfirm = (key: string) => {
  deleteId.value = Number(key)
  showDeleteModal.value = true
}

const handleDelete = () => {
  if (deleteId.value) {
    menuApi.delete(deleteId.value).then((res) => {
      if (res.code === 200) {
        message.success('删除成功')
        showDeleteModal.value = false
        fetchMenus()
      } else {
        message.error(res.msg)
      }
    })
  }
}

const handleNodeClick = (key: string) => {
  router.push(`/menu/edit/${key}`)
}

onMounted(() => {
  fetchMenus()
})
</script>

<template>
  <div class="page-container">
    <NMessageProvider>
      <div class="flex justify-between items-center mb-6">
        <div class="flex items-center">
          <NIcon :component="Menu" class="text-blue-500" :size="24" />
          <span class="text-lg font-bold ml-2">菜单管理</span>
        </div>
        <div class="flex items-center gap-3">
          <div class="flex items-center">
            <NInput
              v-model:value="searchKeyword"
              placeholder="请输入菜单名称"
              :prefix-icon="Search"
              class="w-64"
              @keyup.enter="fetchMenus"
            />
            <NButton @click="fetchMenus" class="ml-2">
              <template #icon>
                <NIcon :component="Search" />
              </template>
              查询
            </NButton>
          </div>
          <NButton type="primary" @click="handleAdd">
            <template #icon>
              <NIcon :component="Add" />
            </template>
            新增菜单
          </NButton>
        </div>
      </div>

      <div class="bg-white rounded-lg shadow-sm p-6">
        <NTree
          :data="treeData"
          :expanded-keys="(treeData || []).map((item) => item.key)"
          :render-label="(option) => {
            return h('div', { class: 'flex items-center justify-between w-full' }, [
              h('span', option.label),
              h(NSpace, null, {
                default: () => [
                  h(NButton, { text: true, size: 'small', onClick: () => handleEdit(option.key) }, {
                    default: () => h(NIcon, { component: Pencil })
                  }),
                  h(NButton, { text: true, size: 'small', type: 'error', onClick: () => handleDeleteConfirm(option.key) }, {
                    default: () => h(NIcon, { component: Trash })
                  })
                ]
              })
            ])
          }"
          @click="handleNodeClick"
          class="cursor-pointer"
        />
      </div>

      <MenuCreateModal v-model:show="showAddModal" @created="fetchMenus" />

      <NModal v-model:show="showDeleteModal" title="确认删除">
        <div class="py-4">确定要删除该菜单吗？</div>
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
