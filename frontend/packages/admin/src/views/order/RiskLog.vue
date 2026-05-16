<!--
 * @Author: fukaidong qiji777@yeah.net
 * @Date: 2026-05-18
 * @LastEditors: fukaidong qiji777@yeah.net
 * @LastEditTime: 2026-05-18
 * @Description: .
-->
<template>
  <div class="risk-log-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>风控拦截日志</span>
        </div>
      </template>

      <!-- 日志列表 -->
      <el-table :data="logList" v-loading="loading" style="width: 100%" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="distributor_id" label="拦截经销商ID" width="120" />
        <el-table-column prop="rule_id" label="触发规则ID" width="100" />
        <el-table-column prop="intercept_reason" label="拦截原因" min-width="200" />
        <el-table-column prop="created_at" label="触发时间" min-width="160" />
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="viewSnapshot(row)">查看快照</el-button>
          </template>
        </el-table-column>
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
import orderApi, { RiskLog } from '@/api/order';
import { ElMessage } from 'element-plus';

const loading = ref(false);
const logList = ref<RiskLog[]>([]);
const total = ref(0);
const page = ref(1);
const size = ref(10);

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await orderApi.getRiskLogs({
      page: page.value,
      size: size.value
    });
    logList.value = res.list || [];
    total.value = res.total || 0;
  } catch (error) {
    // 异常已处理
  } finally {
    loading.value = false;
  }
};

const viewSnapshot = (row: RiskLog) => {
  ElMessage.info(`快照数据：${row.order_snapshot}`);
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
