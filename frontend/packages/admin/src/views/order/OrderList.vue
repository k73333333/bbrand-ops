<template>
  <div class="order-list-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>采购订单管理</span>
        </div>
      </template>
      
      <!-- 搜索栏 -->
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="经销商ID">
          <el-input v-model="searchForm.distributor_id" placeholder="请输入经销商ID" clearable />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch" :loading="loading">查询</el-button>
        </el-form-item>
      </el-form>

      <!-- 订单列表 -->
      <el-table :data="orderList" v-loading="loading" style="width: 100%" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="order_no" label="订单编号" min-width="180" />
        <el-table-column prop="distributor_id" label="经销商ID" width="100" />
        <el-table-column prop="total_amount" label="总金额(分)" width="120" />
        <el-table-column prop="pay_status" label="支付状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.pay_status === 1 ? 'success' : 'warning'">
              {{ row.pay_status === 1 ? '已支付' : '待支付' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="order_status" label="订单状态" width="100">
          <template #default="{ row }">
            <el-tag>{{ getOrderStatusText(row.order_status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" min-width="160" />
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="size"
          :total="total"
          layout="total, sizes, prev, pager, next"
          @size-change="fetchData"
          @current-change="fetchData"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import orderApi, { Order } from '@/api/order';

/**
 * 状态定义与初始化
 */
const loading = ref(false);
const orderList = ref<Order[]>([]);
const total = ref(0);
const page = ref(1);
const size = ref(10);
const searchForm = ref({
  distributor_id: ''
});

/**
 * 获取订单状态文本
 * @param status 状态值
 */
const getOrderStatusText = (status: number) => {
  const map: Record<number, string> = {
    0: '待审核',
    1: '备货中',
    2: '已发货',
    3: '已完成',
    4: '已取消'
  };
  return map[status] || '未知';
};

/**
 * 获取列表数据
 */
const fetchData = async () => {
  loading.value = true;
  try {
    const res = await orderApi.getList({
      page: page.value,
      size: size.value,
      distributor_id: searchForm.value.distributor_id ? Number(searchForm.value.distributor_id) : undefined
    });
    orderList.value = res.list || [];
    total.value = res.total || 0;
  } catch (error) {
    // 错误已在 API 层被 catch，此处只需结束 loading 状态
  } finally {
    loading.value = false;
  }
};

/**
 * 搜索事件
 */
const handleSearch = () => {
  page.value = 1;
  fetchData();
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
