<template>
  <div class="price-log-container">
    <!-- 搜索栏 -->
    <el-card class="search-card">
      <el-form :inline="true" :model="searchForm">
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
        <el-table-column prop="id" label="日志ID" width="80" align="center" />
        <el-table-column prop="sku_id" label="SKU ID" width="100" align="center" />
        <el-table-column prop="type" label="价格类型" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.type === 1" type="info">零售价</el-tag>
            <el-tag v-else-if="row.type === 2" type="warning">阶梯供货价</el-tag>
            <el-tag v-else-if="row.type === 3" type="danger">活动特价</el-tag>
            <el-tag v-else-if="row.type === 4" type="success">限时调价</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="old_price" label="原价格" align="center" />
        <el-table-column prop="new_price" label="新价格" align="center">
          <template #default="{ row }">
            <span :style="{ color: row.new_price > row.old_price ? 'red' : 'green' }">
              {{ row.new_price }}
              <el-icon v-if="row.new_price > row.old_price"><Top /></el-icon>
              <el-icon v-else-if="row.new_price < row.old_price"><Bottom /></el-icon>
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="operator" label="操作人" align="center" />
        <el-table-column prop="reason" label="调价原因" align="center" show-overflow-tooltip />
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
import { Top, Bottom } from '@element-plus/icons-vue';
import priceApi from '../../api/price';

// 搜索表单状态
const searchForm = reactive({
  sku_id: undefined,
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
 * 获取调价日志列表数据
 */
const fetchList = async () => {
  loading.value = true;
  try {
    const params = {
      page: pagination.page,
      size: pagination.size,
      sku_id: searchForm.sku_id ? Number(searchForm.sku_id) : undefined,
    };
    const res = await priceApi.getPriceLog(params);
    tableData.value = res.list || [];
    pagination.total = res.total || 0;
  } catch (error) {
    ElMessage.error('获取日志列表失败');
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
  searchForm.sku_id = undefined;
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

// 页面加载时获取数据
onMounted(() => {
  fetchList();
});
</script>

<style scoped>
.price-log-container {
  padding: 20px;
}
</style>
