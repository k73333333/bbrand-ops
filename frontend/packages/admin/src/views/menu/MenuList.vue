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
  NIcon,
  NTag,
  NTooltip,
  NCard,
  NEmpty
} from 'naive-ui'
import { Add, Pencil, Trash, Menu, Search, ReorderThreeOutline, ExtensionPuzzleOutline, RadioButtonOnOutline } from '@vicons/ionicons5'
import { useRouter } from 'vue-router'
import { menuApi } from '@shared/api'
import { getStatusText } from '@shared/utils'
import MenuFormModal from './components/MenuFormModal.vue'

const router = useRouter()
const message = useMessage()

const treeData = ref<any[]>([])
const expandedKeys = ref<string[]>([])
const showDeleteModal = ref(false)
const deleteId = ref<number | null>(null)
const searchKeyword = ref('')
const showFormModal = ref(false)
const editingId = ref<number | null>(null)

/**
 * 递归获取树结构中所有的 key
 */
const getAllKeys = (menus: any[]): string[] => {
  let keys: string[] = []
  menus.forEach((menu) => {
    keys.push(String(menu.id))
    if (menu.children && menu.children.length > 0) {
      keys = keys.concat(getAllKeys(menu.children))
    }
  })
  return keys
}

/**
 * 获取菜单项对应的图标
 * @param {any} menu 菜单对象
 */
const getMenuIcon = (menu: any) => {
  if (menu.is_menu === 1) {
    return menu.parent_id === 0 ? ReorderThreeOutline : ExtensionPuzzleOutline
  }
  return RadioButtonOnOutline
}

/**
 * 获取菜单列表数据并转换为树形结构
 */
const fetchMenus = () => {
  menuApi.tree({ keyword: searchKeyword.value })
    .then((res) => {
      if (res.code === 200) {
        const convertTree = (menus: any[]): any[] => {
          if (!menus) return []
          return menus.map((menu) => ({
            key: String(menu.id),
            label: menu.name,
            status: menu.status,
            isMenu: menu.is_menu,
            menuIcon: getMenuIcon(menu),
            children: menu.children && menu.children.length > 0 ? convertTree(menu.children) : undefined
          }))
        }
        const data = res.data || []
        treeData.value = convertTree(data)
        
        // 如果是搜索，则展开所有匹配项
        if (searchKeyword.value) {
          expandedKeys.value = getAllKeys(data)
        } else {
          // 默认只展开第一层
          expandedKeys.value = data.map((item: any) => String(item.id))
        }
      } else {
        message.error(res.msg)
      }
    })
    .catch((err) => {
      console.error('***菜单树接口请求失败', err)
      message.error('获取菜单列表失败')
    })
}

const handleAdd = () => {
  editingId.value = null
  showFormModal.value = true
}

const handleEdit = (key: string) => {
  editingId.value = Number(key)
  showFormModal.value = true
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

/**
 * 处理节点点击事件（仅当点击标签时触发编辑）
 */
const handleUpdateSelected = (keys: string[]) => {
  if (keys.length > 0) {
    handleEdit(keys[0])
  }
}

/**
 * 处理展开状态变更
 */
const handleUpdateExpanded = (keys: string[]) => {
  expandedKeys.value = keys
}

onMounted(() => {
  fetchMenus()
})
</script>

<template>
  <div class="p-6 min-h-full bg-gray-50/50">
    <!-- 页面头部 -->
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-4 mb-6">
      <div>
        <div class="flex items-center gap-2 mb-1">
          <div class="p-2 bg-blue-50 rounded-lg">
            <NIcon :component="Menu" class="text-blue-600" :size="24" />
          </div>
          <h1 class="text-2xl font-bold text-gray-800 m-0">菜单管理</h1>
        </div>
        <p class="text-gray-500 text-sm ml-11">管理系统的菜单结构、权限标识及显示状态</p>
      </div>

      <div class="flex flex-wrap items-center gap-3">
        <NInput
          v-model:value="searchKeyword"
          placeholder="搜索菜单名称..."
          clearable
          @keyup.enter="fetchMenus"
          class="min-w-[240px]"
        >
          <template #prefix>
            <NIcon :component="Search" class="text-gray-400" />
          </template>
        </NInput>
        
        <NButton type="primary" secondary @click="fetchMenus">
          查询
        </NButton>

        <NButton type="primary" @click="handleAdd">
          <template #icon>
            <NIcon :component="Add" />
          </template>
          新增菜单
        </NButton>
      </div>
    </div>

    <!-- 树形内容区域 -->
    <NCard :bordered="false" class="shadow-sm rounded-xl">
      <div v-if="treeData.length === 0" class="py-12">
        <NEmpty description="暂无菜单数据">
          <template #extra>
            <NButton size="small" @click="fetchMenus">刷新重试</NButton>
          </template>
        </NEmpty>
      </div>
      
      <NTree
        v-else
        :data="treeData"
        :expanded-keys="expandedKeys"
        block-line
        @update:selected-keys="handleUpdateSelected"
        @update:expanded-keys="handleUpdateExpanded"
        class="menu-tree"
        :render-label="({ option }) => {
          return h('div', { class: 'flex items-center justify-between w-full py-1 group' }, [
            h('div', { class: 'flex items-center gap-3' }, [
              h(NIcon, { 
                component: option.menuIcon as any, 
                class: (option.isMenu as number) === 1 ? 'text-blue-500' : 'text-orange-400',
                size: 18
              }),
              h('span', { class: 'text-[15px] font-medium text-gray-700' }, option.label as string),
              h(NTag, { 
                size: 'small', 
                round: true,
                bordered: false,
                type: (option.status as number) === 1 ? 'success' : 'error',
                class: 'px-2 scale-90 origin-left'
              }, { default: () => getStatusText(option.status as number) })
            ]),
            h(NSpace, { class: 'opacity-0 group-hover:opacity-100 transition-all duration-300 transform translate-x-2 group-hover:translate-x-0' }, {
              default: () => [
                h(NTooltip, { trigger: 'hover' }, {
                  trigger: () => h(NButton, { 
                    circle: true,
                    quaternary: true,
                    size: 'small', 
                    onClick: (e: MouseEvent) => {
                      e.stopPropagation();
                      handleEdit(option.key as string);
                    } 
                  }, {
                    default: () => h(NIcon, { component: Pencil })
                  }),
                  default: () => '编辑菜单'
                }),
                h(NTooltip, { trigger: 'hover' }, {
                  trigger: () => h(NButton, { 
                    circle: true,
                    quaternary: true,
                    size: 'small', 
                    type: 'error', 
                    onClick: (e: MouseEvent) => {
                      e.stopPropagation();
                      handleDeleteConfirm(option.key as string);
                    } 
                  }, {
                    default: () => h(NIcon, { component: Trash })
                  }),
                  default: () => '删除菜单'
                })
              ]
            })
          ])
        }"
      />
    </NCard>

    <!-- 弹窗组件 -->
    <MenuFormModal 
      v-model:show="showFormModal" 
      :menu-id="editingId"
      @success="fetchMenus" 
    />

    <NModal 
      v-model:show="showDeleteModal" 
      preset="dialog"
      type="error"
      title="确认删除"
      content="确定要删除该菜单及其子菜单吗？此操作不可恢复。"
      positive-text="确认删除"
      negative-text="取消"
      @positive-click="handleDelete"
      @negative-click="showDeleteModal = false"
    />
  </div>
</template>

<style scoped>
@reference "../../style.css";

.menu-tree :deep(.n-tree-node-content) {
  @apply transition-colors duration-200;
}
.menu-tree :deep(.n-tree-node-content:hover) {
  @apply bg-blue-50/50;
}
.menu-tree :deep(.n-tree-node-content--selected) {
  @apply bg-blue-50 border-r-4 border-blue-500;
  border-right-style: solid !important;
}
</style>
