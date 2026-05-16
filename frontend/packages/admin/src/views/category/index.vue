<template>
  <div class="category-container">
    <el-card shadow="never">
      <template #header>
        <div class="header-action">
          <span>商品分类管理</span>
          <el-button type="primary" @click="handleAdd(0, 1)">新增一级分类</el-button>
        </div>
      </template>

      <!-- 树形表格，支持拖拽 -->
      <el-table
        :data="categoryTree"
        row-key="id"
        border
        default-expand-all
        :tree-props="{ children: 'children', hasChildren: 'hasChildren' }"
      >
        <el-table-column prop="name" label="分类名称" min-width="200" />
        <el-table-column prop="level" label="层级" width="100">
          <template #default="{ row }">
            <el-tag :type="row.level === 1 ? '' : row.level === 2 ? 'success' : 'warning'">
              {{ row.level }}级分类
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="100" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-switch
              v-model="row.status"
              :active-value="1"
              :inactive-value="0"
              @change="handleStatusChange(row)"
            />
          </template>
        </el-table-column>
        <el-table-column prop="dealer_id" label="经销商权限" width="150">
          <template #default="{ row }">
            <span v-if="row.dealer_id === 0">无限制</span>
            <span v-else>指定经销商({{ row.dealer_id }})</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="row.level < 3"
              type="primary"
              link
              @click="handleAdd(row.id, row.level + 1)"
            >
              新增子类
            </el-button>
            <el-button type="primary" link @click="handleEdit(row)">
              编辑
            </el-button>
            <el-popconfirm title="确定要删除此分类吗？" @confirm="handleDelete(row.id)">
              <template #reference>
                <el-button type="danger" link>删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 分类表单弹窗 -->
    <el-dialog :title="dialogTitle" v-model="dialogVisible" width="500px" @close="resetForm">
      <el-form ref="formRef" :model="formData" :rules="rules" label-width="100px">
        <el-form-item label="分类名称" prop="name">
          <el-input v-model="formData.name" placeholder="请输入分类名称" />
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input-number v-model="formData.sort" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="formData.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="经销商权限" prop="dealer_id">
          <el-input-number v-model="formData.dealer_id" :min="0" placeholder="0为无限制" />
          <div class="form-tip">0表示无限制，其他数值表示绑定指定经销商ID</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitLoading">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { ElMessage } from 'element-plus';
import { categoryApi, type Category } from '@/api/category';

// ================= 状态定义 =================
const categoryTree = ref<Category[]>([]);
const dialogVisible = ref(false);
const dialogTitle = ref('新增分类');
const submitLoading = ref(false);
const formRef = ref();

// 表单数据
const formData = ref<Partial<Category>>({
  parent_id: 0,
  name: '',
  level: 1,
  sort: 0,
  status: 1,
  dealer_id: 0,
});

// 表单校验规则
const rules = {
  name: [{ required: true, message: '请输入分类名称', trigger: 'blur' }],
};

// ================= 方法定义 =================

/**
 * @description 获取分类树数据
 */
const fetchCategoryTree = async () => {
  try {
    categoryTree.value = await categoryApi.getTree();
  } catch (error) {
    ElMessage.error('获取分类列表失败');
  }
};

/**
 * @description 打开新增弹窗
 * @param parentId 父级ID
 * @param level 当前层级
 */
const handleAdd = (parentId: number, level: number) => {
  dialogTitle.value = '新增分类';
  formData.value = {
    parent_id: parentId,
    name: '',
    level,
    sort: 0,
    status: 1,
    dealer_id: 0,
  };
  dialogVisible.value = true;
};

/**
 * @description 打开编辑弹窗
 * @param row 当前行数据
 */
const handleEdit = (row: Category) => {
  dialogTitle.value = '编辑分类';
  formData.value = { ...row };
  dialogVisible.value = true;
};

/**
 * @description 状态切换处理
 * @param row 当前行数据
 */
const handleStatusChange = async (row: Category) => {
  try {
    await categoryApi.update(row.id, { ...row, status: row.status });
    ElMessage.success('状态更新成功');
  } catch (error) {
    row.status = row.status === 1 ? 0 : 1; // 恢复状态
    ElMessage.error('状态更新失败');
  }
};

/**
 * @description 删除分类
 * @param id 分类ID
 */
const handleDelete = async (id: number) => {
  try {
    await categoryApi.delete(id);
    ElMessage.success('删除成功');
    fetchCategoryTree();
  } catch (error: any) {
    ElMessage.error(error.message || '删除失败');
  }
};

/**
 * @description 提交表单
 */
const submitForm = async () => {
  if (!formRef.value) return;
  await formRef.value.validate(async (valid: boolean) => {
    if (valid) {
      submitLoading.value = true;
      try {
        if (formData.value.id) {
          await categoryApi.update(formData.value.id, formData.value);
          ElMessage.success('更新成功');
        } else {
          await categoryApi.create(formData.value);
          ElMessage.success('创建成功');
        }
        dialogVisible.value = false;
        fetchCategoryTree();
      } catch (error: any) {
        ElMessage.error(error.message || '操作失败');
      } finally {
        submitLoading.value = false;
      }
    }
  });
};

/**
 * @description 重置表单
 */
const resetForm = () => {
  formRef.value?.resetFields();
};

// ================= 生命周期 =================
onMounted(() => {
  fetchCategoryTree();
});
</script>

<style scoped>
.category-container {
  padding: 20px;
}
.header-action {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style>
