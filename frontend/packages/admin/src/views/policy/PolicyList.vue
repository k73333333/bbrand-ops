<!--
 * @Author: fukaidong qiji777@yeah.net
 * @Date: 2026-05-18
 * @LastEditors: fukaidong qiji777@yeah.net
 * @LastEditTime: 2026-05-18
 * @Description: .
-->
<template>
  <div class="policy-list-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>经销商政策与考核</span>
        </div>
      </template>

      <!-- 政策列表 -->
      <el-table :data="policyList" v-loading="loading" style="width: 100%" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="level_id" label="等级ID" width="100" />
        <el-table-column prop="policy_type" label="考核类型" width="120">
          <template #default="{ row }">
            <el-tag>{{ row.policy_type === 1 ? '年度任务' : '月度指标' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="target_amount" label="目标金额(分)" width="150" />
        <el-table-column prop="rebate_rate" label="返利比例(%)" width="120" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-switch :model-value="row.status === 1" disabled />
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
import policyApi, { DealerPolicy } from '@/api/policy';

const loading = ref(false);
const policyList = ref<DealerPolicy[]>([]);
const total = ref(0);
const page = ref(1);
const size = ref(10);

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await policyApi.getPolicyList({
      page: page.value,
      size: size.value
    });
    policyList.value = res.list || [];
    total.value = res.total || 0;
  } catch (error) {
    // API层已处理异常
  } finally {
    loading.value = false;
  }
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
