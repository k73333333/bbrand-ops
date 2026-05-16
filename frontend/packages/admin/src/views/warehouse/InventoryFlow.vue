<template>
  <div class="inventory-flow-container">
    <!-- 搜索栏 -->
    <el-card class="search-card">
      <el-form :inline="true" :model="searchForm">
        <el-form-item label="仓库ID">
          <el-input v-model="searchForm.warehouse_id" placeholder="请输入仓库ID" clearable />
        </el-form-item>
        <el-form-item label="SKU ID">
          <el-input v-model="searchForm.sku_id" placeholder="请输入SKU ID" clearable />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 列表 -->
    <el-card class="list-card" style="margin-top: 20px;">
      <el-table :data="tableData" v-loading="loading" border stripe>
        <el-table-column prop="id" label="ID" width="80" align="center" />
        <el-table-column prop="warehouse_id" label="仓库ID" align="center" />
        <el-table-column prop="target_warehouse_id" label="目标仓库ID" align="center">
          <template #default="{ row }">
            {{ row.target_warehouse_id || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="sku_id" label="SKU ID" align="center" />
        <el-table-column prop="type" label="流转类型" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.type === 1" type="success">入库</el-tag>
            <el-tag v-else-if="row.type === 2" type="danger">出库</el-tag>
            <el-tag v-else-if="row.type === 3" type="warning">调拨</el-tag>
            <el-tag v-else-if="row.type === 4" type="info">盘点</el-tag>
            <el-tag v-else-if="row.type === 5">退换货</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="quantity" label="数量" align="center">
          <template #default="{ row }">
            <span :style="{ color: row.quantity > 0 ? 'green' : (row.quantity < 0 ? 'red' : 'inherit') }">
              {{ row.quantity > 0 ? '+' + row.quantity : row.quantity }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="operator" label="操作人" align="center" />
        <el-table-column prop="remark" label="备注" align="center" show-overflow-tooltip />
        <el-table-column prop="created_at" label="操作时间" align="center" width="180" />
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
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue';
import { ElMessage } from 'element-plus';
import warehouseApi from '../../api/warehouse';

// 搜索
const searchForm = reactive({
  warehouse_id: undefined,
  sku_id: undefined,
});

// 分页
const pagination = reactive({
  page: 1,
  size: 10,
  total: 0,
});

const tableData = ref([]);
const loading = ref(false);

const fetchList = async () => {
  loading.value = true;
  try {
    const params = {
      page: pagination.page,
      size: pagination.size,
      warehouse_id: searchForm.warehouse_id ? Number(searchForm.warehouse_id) : undefined,
      sku_id: searchForm.sku_id ? Number(searchForm.sku_id) : undefined,
    };
    const res = await warehouseApi.getInventoryFlowList(params);
    tableData.value = res.list || [];
    pagination.total = res.total || 0;
  } catch (error) {
    ElMessage.error('获取列表失败');
  } finally {
    loading.value = false;
  }
};

const handleSearch = () => {
  pagination.page = 1;
  fetchList();
};

const resetSearch = () => {
  searchForm.warehouse_id = undefined;
  searchForm.sku_id = undefined;
  handleSearch();
};

const handleSizeChange = (val: number) => {
  pagination.size = val;
  fetchList();
};

const handleCurrentChange = (val: number) => {
  pagination.page = val;
  fetchList();
};

onMounted(() => {
  fetchList();
});
</script>

<style scoped>
.inventory-flow-container {
  padding: 20px;
}
</style>
