<template>
  <div class="distributor-container p-6 bg-white rounded-lg shadow-sm">
    <!-- 搜索和操作区域 -->
    <div class="flex justify-between items-center mb-6">
      <n-space>
        <n-input v-model:value="queryParams.keyword" placeholder="账号/公司名称" clearable />
        <n-select
          v-model:value="queryParams.status"
          placeholder="全部状态"
          clearable
          :options="statusOptions"
          style="width: 150px"
        />
        <n-button type="primary" @click="handleSearch">查询</n-button>
        <n-button @click="resetSearch">重置</n-button>
      </n-space>
      <n-button type="primary" @click="handleAdd">新增经销商</n-button>
    </div>

    <!-- 数据表格 -->
    <n-data-table
      :columns="columns"
      :data="tableData"
      :loading="loading"
      :pagination="pagination"
      :bordered="true"
    />

    <!-- 新增/编辑弹窗 -->
    <n-modal v-model:show="dialogVisible" preset="card" :title="dialogTitle" style="width: 600px">
      <n-form
        ref="formRef"
        :model="formData"
        :rules="rules"
        label-placement="left"
        label-width="120"
      >
        <n-divider>基础信息</n-divider>
        <n-form-item label="登录账号" path="account_name">
          <n-input v-model:value="formData.account_name" placeholder="请输入唯一登录账号" :disabled="!!formData.id" />
        </n-form-item>
        <n-form-item label="密码" path="password">
          <n-input
            v-model:value="formData.password"
            type="password"
            show-password-on="click"
            placeholder="不填则默认为 123456 (编辑时为空则不修改)"
          />
        </n-form-item>
        <n-form-item label="公司名称" path="company_name">
          <n-input v-model:value="formData.company_name" placeholder="请输入企业执照上的公司名称" />
        </n-form-item>
        
        <n-grid :cols="2" :x-gap="20">
          <n-form-item-gi label="联系人" path="contact_person">
            <n-input v-model:value="formData.contact_person" placeholder="负责人姓名" />
          </n-form-item-gi>
          <n-form-item-gi label="联系电话" path="contact_phone">
            <n-input v-model:value="formData.contact_phone" placeholder="负责人手机号" />
          </n-form-item-gi>
        </n-grid>

        <n-divider>业务与防串货配置</n-divider>
        <n-grid :cols="2" :x-gap="20">
          <n-form-item-gi label="经销商层级" path="level_id">
            <n-input-number v-model:value="formData.level_id" :min="1" />
          </n-form-item-gi>
          <n-form-item-gi label="上级经销商" path="parent_id">
            <n-input-number v-model:value="formData.parent_id" :min="0" placeholder="0为直属" />
          </n-form-item-gi>
        </n-grid>
        
        <n-form-item label="所属区域编码" path="region_code">
          <n-input v-model:value="formData.region_code" placeholder="输入区域编码，如: CN-GD-GZ" />
        </n-form-item>
        <n-form-item label="允许跨区销售" path="allowed_regions">
          <n-input v-model:value="formData.allowed_regions" placeholder="JSON数组，如: ['CN-GD-SZ', 'CN-GD-FS']" />
          <template #feedback>配置允许售卖的其他区域，用于区域保护与防串货逻辑</template>
        </n-form-item>

        <n-divider>权限管控</n-divider>
        <n-form-item label="允许改价" path="can_modify_price">
          <n-switch v-model:value="formData.can_modify_price" />
          <span class="ml-2 text-gray-500 text-xs">是否允许修改下级或客户的售价</span>
        </n-form-item>
        <n-form-item label="查看底价" path="can_view_cost">
          <n-switch v-model:value="formData.can_view_cost" />
          <span class="ml-2 text-gray-500 text-xs">是否允许查看进货底价/成本价</span>
        </n-form-item>

        <n-form-item class="flex justify-end mt-4">
          <n-space>
            <n-button @click="dialogVisible = false">取消</n-button>
            <n-button type="primary" :loading="submitLoading" @click="submitForm">确定</n-button>
          </n-space>
        </n-form-item>
      </n-form>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, h } from 'vue';
import {
  NSpace, NInput, NSelect, NButton, NDataTable, NModal, NForm,
  NFormItem, NGrid, NFormItemGi, NInputNumber, NDivider, NSwitch, NTag, useMessage
} from 'naive-ui';
import distributorApi, { type DistributorInfo } from '@/api/distributor';

// ================= 状态定义 =================
const message = useMessage();
const loading = ref(false);
const tableData = ref<DistributorInfo[]>([]);

const statusOptions = [
  { label: '正常', value: 1 },
  { label: '冻结', value: 2 }
];

const queryParams = reactive({
  page: 1,
  size: 10,
  keyword: '',
  status: undefined as number | undefined
});

const pagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0,
  showSizePicker: true,
  pageSizes: [10, 20, 50, 100],
  onChange: (page: number) => {
    pagination.page = page;
    queryParams.page = page;
    fetchList();
  },
  onUpdatePageSize: (pageSize: number) => {
    pagination.pageSize = pageSize;
    pagination.page = 1;
    queryParams.size = pageSize;
    queryParams.page = 1;
    fetchList();
  }
});

// 表格列定义
const columns = [
  { title: 'ID', key: 'id', width: 80, align: 'center' as const },
  { title: '登录账号', key: 'account_name', width: 120 },
  { title: '公司名称', key: 'company_name', minWidth: 150 },
  { 
    title: '层级', 
    key: 'level_id', 
    width: 80,
    align: 'center' as const,
    render(row: DistributorInfo) {
      return h(NTag, { type: 'info', size: 'small' }, { default: () => `LV ${row.level_id}` });
    }
  },
  { title: '所在区域', key: 'region_code', width: 120 },
  { title: '联系人', key: 'contact_person', width: 100 },
  { 
    title: '权限', 
    key: 'perms', 
    width: 180,
    render(row: DistributorInfo) {
      return h(NSpace, { size: 'small' }, {
        default: () => [
          h(NTag, { type: row.can_modify_price ? 'success' : 'error', size: 'small' }, { default: () => `改价: ${row.can_modify_price ? '允许' : '禁止'}` }),
          h(NTag, { type: row.can_view_cost ? 'success' : 'error', size: 'small' }, { default: () => `看底价: ${row.can_view_cost ? '允许' : '禁止'}` })
        ]
      });
    }
  },
  { 
    title: '状态', 
    key: 'status', 
    width: 100,
    align: 'center' as const,
    render(row: DistributorInfo) {
      return h(NSwitch, {
        value: row.status === 1,
        onUpdateValue: (val: boolean) => handleStatusChange(row, val ? 1 : 2)
      });
    }
  },
  {
    title: '操作',
    key: 'actions',
    width: 150,
    align: 'center' as const,
    render(row: DistributorInfo) {
      return h(NSpace, { justify: 'center' }, {
        default: () => [
          h(NButton, { size: 'small', type: 'primary', tertiary: true, onClick: () => handleEdit(row) }, { default: () => '编辑' }),
          h(NButton, { size: 'small', type: 'error', tertiary: true, onClick: () => handleDelete(row.id) }, { default: () => '删除' })
        ]
      });
    }
  }
];

// 弹窗表单
const dialogVisible = ref(false);
const dialogTitle = ref('新增经销商');
const submitLoading = ref(false);
const formRef = ref();

const formData = ref<Partial<DistributorInfo> & { password?: string }>({
  level_id: 1,
  parent_id: 0,
  account_name: '',
  password: '',
  company_name: '',
  contact_person: '',
  contact_phone: '',
  status: 1,
  region_code: '',
  allowed_regions: '[]',
  can_modify_price: false,
  can_view_cost: false
});

const rules = {
  account_name: { required: true, message: '请输入登录账号', trigger: 'blur' },
  company_name: { required: true, message: '请输入公司名称', trigger: 'blur' },
  level_id: { required: true, type: 'number', message: '请选择层级', trigger: ['blur', 'change'] }
};

// ================= 方法定义 =================

/**
 * @description 获取经销商列表数据
 */
const fetchList = async () => {
  loading.value = true;
  try {
    const res = await distributorApi.getList(queryParams);
    tableData.value = res.list || [];
    pagination.itemCount = res.total || 0;
  } catch (error: any) {
    message.error(error.message || '获取列表失败');
  } finally {
    loading.value = false;
  }
};

/**
 * @description 搜索
 */
const handleSearch = () => {
  queryParams.page = 1;
  pagination.page = 1;
  fetchList();
};

/**
 * @description 重置搜索
 */
const resetSearch = () => {
  queryParams.keyword = '';
  queryParams.status = undefined;
  handleSearch();
};

/**
 * @description 打开新增弹窗
 */
const handleAdd = () => {
  dialogTitle.value = '新增经销商';
  formData.value = {
    level_id: 1,
    parent_id: 0,
    account_name: '',
    password: '',
    company_name: '',
    contact_person: '',
    contact_phone: '',
    status: 1,
    region_code: '',
    allowed_regions: '[]',
    can_modify_price: false,
    can_view_cost: false
  };
  dialogVisible.value = true;
};

/**
 * @description 打开编辑弹窗
 * @param row 经销商行数据
 */
const handleEdit = (row: DistributorInfo) => {
  dialogTitle.value = '编辑经销商';
  formData.value = { 
    ...row,
    password: '' // 密码置空，不填不修改
  };
  dialogVisible.value = true;
};

/**
 * @description 提交表单（创建/更新）
 */
const submitForm = async () => {
  formRef.value?.validate(async (errors: any) => {
    if (!errors) {
      submitLoading.value = true;
      try {
        if (formData.value.id) {
          await distributorApi.updateDistributor(formData.value.id, formData.value);
          message.success('更新成功');
        } else {
          await distributorApi.createDistributor(formData.value);
          message.success('创建成功');
        }
        dialogVisible.value = false;
        fetchList();
      } catch (error: any) {
        message.error(error.message || '操作失败');
      } finally {
        submitLoading.value = false;
      }
    }
  });
};

/**
 * @description 更新经销商状态
 * @param row 经销商行数据
 * @param status 目标状态
 */
const handleStatusChange = async (row: DistributorInfo, status: number) => {
  try {
    await distributorApi.updateStatus(row.id, status);
    message.success('状态更新成功');
    row.status = status;
  } catch (error: any) {
    message.error(error.message || '状态更新失败');
  }
};

/**
 * @description 删除经销商
 * @param id 经销商ID
 */
const handleDelete = async (id: number) => {
  try {
    await distributorApi.deleteDistributor(id);
    message.success('删除成功');
    fetchList();
  } catch (error: any) {
    message.error(error.message || '删除失败');
  }
};

// ================= 生命周期 =================
onMounted(() => {
  fetchList();
});
</script>

<style scoped>
.ml-2 {
  margin-left: 8px;
}
</style>
