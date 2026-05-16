<template>
  <div class="price-list-container">
    <!-- 搜索栏 -->
    <el-card class="search-card">
      <el-form :inline="true" :model="searchForm">
        <el-form-item label="SKU ID">
          <el-input v-model="searchForm.sku_id" placeholder="请输入SKU ID" clearable />
        </el-form-item>
        <el-form-item label="价格类型">
          <el-select v-model="searchForm.type" placeholder="请选择价格类型" clearable>
            <el-option label="零售价" :value="1" />
            <el-option label="阶梯供货价" :value="2" />
            <el-option label="活动特价" :value="3" />
            <el-option label="限时调价" :value="4" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="resetSearch">重置</el-button>
          <el-button type="success" @click="openSetPriceDialog">设置价格</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 列表 -->
    <el-card class="list-card" style="margin-top: 20px;">
      <el-table :data="tableData" v-loading="loading" border stripe>
        <el-table-column prop="id" label="ID" width="80" align="center" />
        <el-table-column prop="sku_id" label="SKU ID" width="100" align="center" />
        <el-table-column prop="type" label="价格类型" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.type === 1" type="info">零售价</el-tag>
            <el-tag v-else-if="row.type === 2" type="warning">阶梯供货价</el-tag>
            <el-tag v-else-if="row.type === 3" type="danger">活动特价</el-tag>
            <el-tag v-else-if="row.type === 4" type="success">限时调价</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="price" label="价格" align="center" />
        <el-table-column prop="min_qty" label="起订量(阶梯价)" align="center" />
        <el-table-column prop="start_time" label="开始时间" align="center" />
        <el-table-column prop="end_time" label="结束时间" align="center" />
        <el-table-column prop="status" label="状态" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">{{ row.status === 1 ? '生效' : '失效' }}</el-tag>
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

    <!-- 设置价格弹窗 -->
    <el-dialog v-model="dialogVisible" title="设置/调整价格" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="SKU ID" prop="sku_id">
          <el-input-number v-model="form.sku_id" :min="1" style="width: 100%;" />
        </el-form-item>
        <el-form-item label="价格类型" prop="type">
          <el-select v-model="form.type" placeholder="请选择" style="width: 100%;">
            <el-option label="零售价" :value="1" />
            <el-option label="阶梯供货价" :value="2" />
            <el-option label="活动特价" :value="3" />
            <el-option label="限时调价" :value="4" />
          </el-select>
        </el-form-item>
        <el-form-item label="价格" prop="price">
          <el-input-number v-model="form.price" :precision="2" :step="0.1" :min="0" style="width: 100%;" />
        </el-form-item>
        <el-form-item label="起订量" prop="min_qty" v-if="form.type === 2">
          <el-input-number v-model="form.min_qty" :min="1" style="width: 100%;" />
        </el-form-item>
        <el-form-item label="生效时间" v-if="form.type === 3 || form.type === 4">
          <el-date-picker
            v-model="timeRange"
            type="datetimerange"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 100%;"
          />
        </el-form-item>
        <el-form-item label="操作人" prop="operator">
          <el-input v-model="form.operator" placeholder="请输入操作人" />
        </el-form-item>
        <el-form-item label="调价原因" prop="reason">
          <el-input v-model="form.reason" type="textarea" placeholder="请输入调价原因" />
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
import { ElMessage } from 'element-plus';
import priceApi from '../../api/price';

// 搜索表单状态
const searchForm = reactive({
  sku_id: undefined,
  type: undefined,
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
 * 获取价格列表数据
 */
const fetchList = async () => {
  loading.value = true;
  try {
    const params = {
      page: pagination.page,
      size: pagination.size,
      sku_id: searchForm.sku_id ? Number(searchForm.sku_id) : undefined,
      type: searchForm.type,
    };
    const res = await priceApi.getPriceList(params);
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
  searchForm.sku_id = undefined;
  searchForm.type = undefined;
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
const submitLoading = ref(false);
const formRef = ref();

// 弹窗表单数据
const form = reactive({
  sku_id: 1,
  type: 1,
  price: 0,
  min_qty: 0,
  operator: 'admin',
  reason: '',
});
const timeRange = ref<[string, string] | null>(null);

// 表单校验规则
const rules = {
  sku_id: [{ required: true, message: 'SKU ID不能为空', trigger: 'blur' }],
  type: [{ required: true, message: '请选择价格类型', trigger: 'change' }],
  price: [{ required: true, message: '请输入价格', trigger: 'blur' }],
  operator: [{ required: true, message: '请输入操作人', trigger: 'blur' }],
};

/**
 * 打开设置价格弹窗
 */
const openSetPriceDialog = () => {
  Object.assign(form, {
    sku_id: 1,
    type: 1,
    price: 0,
    min_qty: 0,
    operator: 'admin',
    reason: '',
  });
  timeRange.value = null;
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
        const payload = {
          ...form,
          start_time: timeRange.value ? timeRange.value[0] : undefined,
          end_time: timeRange.value ? timeRange.value[1] : undefined,
        };
        await priceApi.setPrice(payload);
        ElMessage.success('设置成功');
        dialogVisible.value = false;
        fetchList();
      } catch (error) {
        ElMessage.error('设置失败');
      } finally {
        submitLoading.value = false;
      }
    }
  });
};

// 页面加载时获取数据
onMounted(() => {
  fetchList();
});
</script>

<style scoped>
.price-list-container {
  padding: 20px;
}
</style>
