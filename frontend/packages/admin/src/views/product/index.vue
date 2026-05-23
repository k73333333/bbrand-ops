<script setup lang="ts">
import { ref, onMounted } from 'vue';
import {
  NCard, NSpace, NForm, NFormItem, NInput, NButton, NDataTable,
  NTag, NModal, NInputNumber, NSwitch, NDatePicker, useMessage,
  NSelect, NDivider
} from 'naive-ui';
import { productApi, type Product, type Sku } from '@/api/product';

const message = useMessage();
const loading = ref(false);
const list = ref<Product[]>([]);
const total = ref(0);
const page = ref(1);
const size = ref(10);

const searchForm = ref({
  keyword: '',
  category_id: null
});

const statusOptions = [
  { label: '全部', value: null },
  { label: '上架', value: 1 },
  { label: '下架', value: 0 }
];

const columns = [
  { title: 'ID', key: 'id', width: 80 },
  { title: '商品名称', key: 'name' },
  { title: '分类ID', key: 'category_id', width: 100 },
  { title: '状态', key: 'status', width: 100 },
  { title: '是否预售', key: 'is_presale', width: 100 },
  { title: '全局限购', key: 'purchase_limit', width: 100 },
  { title: '创建时间', key: 'created_at' },
  { title: '操作', key: 'actions', width: 280 }
];

const fetchList = async () => {
  loading.value = true;
  try {
    const res = await productApi.getList({
      page: page.value,
      size: size.value,
      keyword: searchForm.value.keyword,
      category_id: searchForm.value.category_id || undefined
    });
    list.value = res.list || [];
    total.value = res.total || 0;
  } catch (error) {
    message.error('获取列表失败');
  } finally {
    loading.value = false;
  }
};

const handleSearch = () => {
  page.value = 1;
  fetchList();
};

const resetSearch = () => {
  searchForm.value = { keyword: '', category_id: null };
  handleSearch();
};

// ================= 表单 =================
const modalVisible = ref(false);
const modalTitle = ref('新增商品');
const submitLoading = ref(false);
const formRef = ref();

const formData = ref<Partial<Product>>({
  id: 0,
  name: '',
  category_id: 1,
  description: '',
  content: '',
  status: 1,
  is_presale: false,
  presale_time: '',
  purchase_limit: 0,
  tags: '',
  skus: []
});

const rules = {
  name: { required: true, message: '请输入商品名称', trigger: 'blur' },
  category_id: { required: true, type: 'number', message: '请输入分类ID', trigger: 'blur' }
};

const handleAdd = () => {
  modalTitle.value = '新增商品';
  formData.value = {
    id: 0,
    name: '',
    category_id: 1,
    description: '',
    content: '',
    status: 1,
    is_presale: false,
    presale_time: '',
    purchase_limit: 0,
    tags: '',
    skus: []
  };
  modalVisible.value = true;
};

const handleEdit = async (id: number) => {
  modalTitle.value = '编辑商品';
  try {
    const info = await productApi.getInfo(id);
    formData.value = { ...info };
    modalVisible.value = true;
  } catch (error) {
    message.error('获取详情失败');
  }
};

const handleDelete = async (id: number) => {
  try {
    await productApi.delete(id);
    message.success('删除成功');
    fetchList();
  } catch (error) {
    message.error('删除失败');
  }
};

const submitForm = async () => {
  try {
    await formRef.value?.validate();
  } catch (errors) {
    return;
  }

  submitLoading.value = true;
  try {
    if (formData.value.id) {
      await productApi.update(formData.value.id, formData.value);
      message.success('更新成功');
    } else {
      await productApi.create(formData.value);
      message.success('创建成功');
    }
    modalVisible.value = false;
    fetchList();
  } catch (error) {
    message.error('保存失败');
  } finally {
    submitLoading.value = false;
  }
};

// ================= 管控规则 =================
const ruleModalVisible = ref(false);
const ruleForm = ref({
  spu_id: 0,
  distributor_id: null,
  status: 1,
  purchase_limit: 0
});

const handleDistributorRule = (id: number) => {
  ruleForm.value = {
    spu_id: id,
    distributor_id: null,
    status: 1,
    purchase_limit: 0
  };
  ruleModalVisible.value = true;
};

const submitRuleForm = async () => {
  if (!ruleForm.value.distributor_id) {
    message.warning('请输入经销商ID');
    return;
  }
  try {
    await productApi.setDistributorRule({
      spu_id: ruleForm.value.spu_id,
      distributor_id: ruleForm.value.distributor_id,
      status: ruleForm.value.status,
      purchase_limit: ruleForm.value.purchase_limit
    });
    message.success('设置成功');
    ruleModalVisible.value = false;
  } catch (e) {
    message.error('设置失败');
  }
};

onMounted(() => {
  fetchList();
});
</script>

<template>
  <NSpace vertical size="large">
    <NCard>
      <NForm inline :model="searchForm" label-placement="left">
        <NFormItem label="商品名称">
          <NInput v-model:value="searchForm.keyword" placeholder="请输入商品名称" clearable />
        </NFormItem>
        <NFormItem>
          <NSpace>
            <NButton type="primary" @click="handleSearch">搜索</NButton>
            <NButton @click="resetSearch">重置</NButton>
            <NButton type="success" @click="handleAdd">新增商品</NButton>
          </NSpace>
        </NFormItem>
      </NForm>
    </NCard>

    <NCard>
      <NDataTable
        :columns="columns"
        :data="list"
        :loading="loading"
        :pagination="{
          page,
          pageSize: size,
          itemCount: total,
          onChange: (p) => { page = p; fetchList(); },
          onUpdatePageSize: (s) => { size = s; page = 1; fetchList(); }
        }"
      >
        <template #cell(status)="{ row }">
          <NTag :type="row.status === 1 ? 'success' : 'info'">
            {{ row.status === 1 ? '上架' : '下架' }}
          </NTag>
        </template>
        <template #cell(is_presale)="{ row }">
          <NTag :type="row.is_presale ? 'warning' : 'default'">
            {{ row.is_presale ? '是' : '否' }}
          </NTag>
        </template>
        <template #cell(actions)="{ row }">
          <NSpace>
            <NButton size="small" type="primary" @click="handleEdit(row.id)">编辑</NButton>
            <NButton size="small" type="warning" @click="handleDistributorRule(row.id)">管控规则</NButton>
            <NButton size="small" type="error" @click="handleDelete(row.id)">删除</NButton>
          </NSpace>
        </template>
      </NDataTable>
    </NCard>

    <NModal v-model:show="modalVisible" preset="card" :title="modalTitle" style="width: 800px; max-height: 80vh; overflow-y: auto;">
      <NForm ref="formRef" :model="formData" :rules="rules" label-width="120" label-placement="left">
        <NDivider>基础信息</NDivider>
        <NFormItem label="商品名称" path="name">
          <NInput v-model:value="formData.name" placeholder="请输入商品名称" />
        </NFormItem>
        <NFormItem label="分类ID" path="category_id">
          <NInputNumber v-model:value="formData.category_id" placeholder="请输入分类ID" />
        </NFormItem>
        <NFormItem label="状态">
          <NSwitch v-model:value="formData.status" :checked-value="1" :unchecked-value="0">
            <template #checked>上架</template>
            <template #unchecked>下架</template>
          </NSwitch>
        </NFormItem>
        
        <NDivider>预售与限购(全局)</NDivider>
        <NFormItem label="是否预售">
          <NSwitch v-model:value="formData.is_presale" />
        </NFormItem>
        <NFormItem label="预售开始时间" v-if="formData.is_presale">
          <NInput v-model:value="formData.presale_time" placeholder="格式如 2026-01-01 10:00:00" />
        </NFormItem>
        <NFormItem label="全局限购数">
          <NInputNumber v-model:value="formData.purchase_limit" :min="0" placeholder="0为不限购" />
        </NFormItem>
        <NFormItem label="营销标签">
          <NInput v-model:value="formData.tags" placeholder="逗号分隔" />
        </NFormItem>

        <NDivider>图文详情</NDivider>
        <NFormItem label="商品简述">
          <NInput v-model:value="formData.description" type="textarea" />
        </NFormItem>
        <NFormItem label="详情内容">
          <NInput v-model:value="formData.content" type="textarea" :rows="6" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="modalVisible = false">取消</NButton>
          <NButton type="primary" @click="submitForm" :loading="submitLoading">提交保存</NButton>
        </NSpace>
      </template>
    </NModal>

    <!-- 经销商规则弹窗 -->
    <NModal v-model:show="ruleModalVisible" preset="card" title="设置指定经销商商品规则" style="width: 500px;">
      <NForm :model="ruleForm" label-width="120" label-placement="left">
        <NFormItem label="SPU ID">
          <NInputNumber v-model:value="ruleForm.spu_id" disabled />
        </NFormItem>
        <NFormItem label="经销商ID">
          <NInputNumber v-model:value="ruleForm.distributor_id" placeholder="请输入经销商ID" />
        </NFormItem>
        <NFormItem label="管控状态">
          <NSelect v-model:value="ruleForm.status" :options="[
            {label: '允许销售', value: 1},
            {label: '禁止销售', value: 2}
          ]" />
        </NFormItem>
        <NFormItem label="专属限购数">
          <NInputNumber v-model:value="ruleForm.purchase_limit" :min="0" placeholder="0表示不限购" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="ruleModalVisible = false">取消</NButton>
          <NButton type="primary" @click="submitRuleForm">确认设置</NButton>
        </NSpace>
      </template>
    </NModal>
  </NSpace>
</template>
