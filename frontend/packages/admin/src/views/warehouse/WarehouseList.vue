<template>
  <div class="warehouse-list-container">
    <!-- 搜索栏 -->
    <el-card class="search-card">
      <el-form :inline="true" :model="searchForm">
        <el-form-item label="关键字">
          <el-input v-model="searchForm.keyword" placeholder="请输入仓库名称" clearable />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="resetSearch">重置</el-button>
          <el-button type="success" @click="openDialog('add')">新增仓库</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 列表 -->
    <el-card class="list-card" style="margin-top: 20px;">
      <el-table :data="tableData" v-loading="loading" border stripe>
        <el-table-column prop="id" label="ID" width="80" align="center" />
        <el-table-column prop="name" label="仓库名称" align="center" />
        <el-table-column prop="location" label="位置" align="center" show-overflow-tooltip />
        <el-table-column prop="manager" label="负责人" align="center" />
        <el-table-column prop="contact" label="联系方式" align="center" />
        <el-table-column prop="status" label="状态" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">{{ row.status === 1 ? '启用' : '禁用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" align="center" width="180" />
        <el-table-column label="操作" align="center" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="openDialog('edit', row)">编辑</el-button>
            <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container" style="margin-top: 20px; text-align: right;">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 表单弹窗 -->
    <el-dialog v-model="dialogVisible" :title="dialogType === 'add' ? '新增仓库' : '编辑仓库'" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入仓库名称" />
        </el-form-item>
        <el-form-item label="位置" prop="location">
          <el-input v-model="form.location" placeholder="请输入位置" />
        </el-form-item>
        <el-form-item label="负责人" prop="manager">
          <el-input v-model="form.manager" placeholder="请输入负责人" />
        </el-form-item>
        <el-form-item label="联系方式" prop="contact">
          <el-input v-model="form.contact" placeholder="请输入联系方式" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm" :loading="submitLoading">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import warehouseApi from '../../api/warehouse';

// 搜索表单状态
const searchForm = reactive({
  keyword: '',
});

// 分页状态
const pagination = reactive({
  page: 1,
  size: 10,
  total: 0,
});

// 列表数据状态
const tableData = ref([]);
const loading = ref(false);

/**
 * 获取仓库列表数据
 */
const fetchList = async () => {
  loading.value = true;
  try {
    const params = {
      page: pagination.page,
      size: pagination.size,
      keyword: searchForm.keyword,
    };
    const res = await warehouseApi.getWarehouseList(params);
    tableData.value = res.list || [];
    pagination.total = res.total || 0;
  } catch (error) {
    ElMessage.error('获取列表失败');
  } finally {
    loading.value = false;
  }
};

/**
 * 搜索与重置
 */
const handleSearch = () => {
  pagination.page = 1;
  fetchList();
};

const resetSearch = () => {
  searchForm.keyword = '';
  handleSearch();
};

/**
 * 分页操作
 */
const handleSizeChange = (val: number) => {
  pagination.size = val;
  fetchList();
};

const handleCurrentChange = (val: number) => {
  pagination.page = val;
  fetchList();
};

// --- 弹窗与表单逻辑 ---
const dialogVisible = ref(false);
const dialogType = ref<'add' | 'edit'>('add');
const submitLoading = ref(false);
const formRef = ref();

const form = reactive({
  id: 0,
  name: '',
  location: '',
  manager: '',
  contact: '',
  status: 1,
});

const rules = {
  name: [{ required: true, message: '仓库名称不能为空', trigger: 'blur' }],
};

/**
 * 打开弹窗
 */
const openDialog = (type: 'add' | 'edit', row?: any) => {
  dialogType.value = type;
  if (type === 'add') {
    Object.assign(form, { id: 0, name: '', location: '', manager: '', contact: '', status: 1 });
  } else if (row) {
    Object.assign(form, { ...row });
  }
  dialogVisible.value = true;
};

/**
 * 提交表单
 */
const submitForm = async () => {
  if (!formRef.value) return;
  await formRef.value.validate(async (valid: boolean) => {
    if (valid) {
      submitLoading.value = true;
      try {
        if (dialogType.value === 'add') {
          await warehouseApi.createWarehouse(form);
          ElMessage.success('创建成功');
        } else {
          await warehouseApi.updateWarehouse(form.id, form);
          ElMessage.success('更新成功');
        }
        dialogVisible.value = false;
        fetchList();
      } catch (error) {
        ElMessage.error(dialogType.value === 'add' ? '创建失败' : '更新失败');
      } finally {
        submitLoading.value = false;
      }
    }
  });
};

/**
 * 删除操作
 */
const handleDelete = (row: any) => {
  ElMessageBox.confirm('确认删除该仓库吗?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  }).then(async () => {
    try {
      await warehouseApi.deleteWarehouse(row.id);
      ElMessage.success('删除成功');
      fetchList();
    } catch (error) {
      ElMessage.error('删除失败');
    }
  }).catch(() => {});
};

onMounted(() => {
  fetchList();
});
</script>

<style scoped>
.warehouse-list-container {
  padding: 20px;
}
</style>
