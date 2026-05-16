<template>
  <div class="inventory-list-container">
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
          <el-button type="success" @click="openFlowDialog">库存流转操作</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 列表 -->
    <el-card class="list-card" style="margin-top: 20px;">
      <el-table :data="tableData" v-loading="loading" border stripe>
        <el-table-column prop="id" label="ID" width="80" align="center" />
        <el-table-column prop="warehouse_id" label="仓库ID" align="center" />
        <el-table-column prop="sku_id" label="SKU ID" align="center" />
        <el-table-column prop="stock" label="总库存" align="center" />
        <el-table-column prop="locked_stock" label="锁定库存" align="center" />
        <el-table-column label="可用库存" align="center">
          <template #default="{ row }">
            {{ row.stock - row.locked_stock }}
          </template>
        </el-table-column>
        <el-table-column prop="warning_stock" label="预警库存" align="center">
          <template #default="{ row }">
            <span :style="{ color: (row.stock - row.locked_stock) <= row.warning_stock ? 'red' : 'inherit' }">
              {{ row.warning_stock }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="操作" align="center" width="120">
          <template #default="{ row }">
            <el-button type="primary" link @click="openWarningDialog(row)">设置预警</el-button>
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

    <!-- 设置预警库存弹窗 -->
    <el-dialog v-model="warningDialogVisible" title="设置预警库存" width="400px">
      <el-form :model="warningForm" :rules="warningRules" ref="warningFormRef" label-width="100px">
        <el-form-item label="预警库存" prop="warning_stock">
          <el-input-number v-model="warningForm.warning_stock" :min="0" style="width: 100%;" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="warningDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitWarning" :loading="submitLoading">确定</el-button>
        </span>
      </template>
    </el-dialog>

    <!-- 库存流转弹窗 -->
    <el-dialog v-model="flowDialogVisible" title="库存流转" width="500px">
      <el-form :model="flowForm" :rules="flowRules" ref="flowFormRef" label-width="100px">
        <el-form-item label="源仓库ID" prop="warehouse_id">
          <el-input-number v-model="flowForm.warehouse_id" :min="1" style="width: 100%;" />
        </el-form-item>
        <el-form-item label="流转类型" prop="type">
          <el-select v-model="flowForm.type" placeholder="请选择" style="width: 100%;">
            <el-option label="入库" :value="1" />
            <el-option label="出库" :value="2" />
            <el-option label="调拨" :value="3" />
            <el-option label="盘点" :value="4" />
            <el-option label="退换货" :value="5" />
          </el-select>
        </el-form-item>
        <el-form-item label="目标仓库ID" prop="target_warehouse_id" v-if="flowForm.type === 3">
          <el-input-number v-model="flowForm.target_warehouse_id" :min="1" style="width: 100%;" />
        </el-form-item>
        <el-form-item label="SKU ID" prop="sku_id">
          <el-input-number v-model="flowForm.sku_id" :min="1" style="width: 100%;" />
        </el-form-item>
        <el-form-item :label="flowForm.type === 4 ? '差异数量' : '数量'" prop="quantity">
          <el-input-number v-model="flowForm.quantity" style="width: 100%;" />
          <div v-if="flowForm.type === 4" style="font-size: 12px; color: #999;">正数表示盘盈入库，负数表示盘亏出库</div>
        </el-form-item>
        <el-form-item label="操作人" prop="operator">
          <el-input v-model="flowForm.operator" placeholder="请输入操作人" />
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input v-model="flowForm.remark" type="textarea" placeholder="请输入备注" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="flowDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitFlow" :loading="flowSubmitLoading">确定</el-button>
        </span>
      </template>
    </el-dialog>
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
    const res = await warehouseApi.getInventoryList(params);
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

// 设置预警库存
const warningDialogVisible = ref(false);
const submitLoading = ref(false);
const warningFormRef = ref();
const warningForm = reactive({
  id: 0,
  warning_stock: 0,
});
const warningRules = {
  warning_stock: [{ required: true, message: '请输入预警库存', trigger: 'blur' }],
};

const openWarningDialog = (row: any) => {
  warningForm.id = row.id;
  warningForm.warning_stock = row.warning_stock;
  warningDialogVisible.value = true;
};

const submitWarning = async () => {
  if (!warningFormRef.value) return;
  await warningFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      submitLoading.value = true;
      try {
        await warehouseApi.setWarningStock(warningForm);
        ElMessage.success('设置成功');
        warningDialogVisible.value = false;
        fetchList();
      } catch (error) {
        ElMessage.error('设置失败');
      } finally {
        submitLoading.value = false;
      }
    }
  });
};

// 库存流转
const flowDialogVisible = ref(false);
const flowSubmitLoading = ref(false);
const flowFormRef = ref();
const flowForm = reactive({
  warehouse_id: 1,
  target_warehouse_id: undefined,
  sku_id: 1,
  type: 1,
  quantity: 0,
  operator: 'admin',
  remark: '',
});
const flowRules = {
  warehouse_id: [{ required: true, message: '不能为空', trigger: 'blur' }],
  sku_id: [{ required: true, message: '不能为空', trigger: 'blur' }],
  type: [{ required: true, message: '不能为空', trigger: 'change' }],
  quantity: [{ required: true, message: '不能为空', trigger: 'blur' }],
  operator: [{ required: true, message: '不能为空', trigger: 'blur' }],
};

const openFlowDialog = () => {
  Object.assign(flowForm, {
    warehouse_id: 1,
    target_warehouse_id: undefined,
    sku_id: 1,
    type: 1,
    quantity: 0,
    operator: 'admin',
    remark: '',
  });
  flowDialogVisible.value = true;
};

const submitFlow = async () => {
  if (!flowFormRef.value) return;
  await flowFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      flowSubmitLoading.value = true;
      try {
        await warehouseApi.inventoryFlow(flowForm);
        ElMessage.success('操作成功');
        flowDialogVisible.value = false;
        fetchList();
      } catch (error) {
        ElMessage.error('操作失败');
      } finally {
        flowSubmitLoading.value = false;
      }
    }
  });
};

onMounted(() => {
  fetchList();
});
</script>

<style scoped>
.inventory-list-container {
  padding: 20px;
}
</style>
