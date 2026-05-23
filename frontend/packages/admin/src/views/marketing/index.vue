<script setup lang="ts">
import { ref, onMounted } from 'vue';
import {
  NCard, NSpace, NForm, NFormItem, NInput, NButton, NDataTable,
  NTag, NModal, NInputNumber, NSwitch, NDatePicker, useMessage,
  NSelect
} from 'naive-ui';
import { marketingApi, type Campaign } from '@/api/marketing';

const message = useMessage();
const loading = ref(false);
const list = ref<Campaign[]>([]);
const total = ref(0);
const page = ref(1);
const size = ref(10);

const searchForm = ref({
  keyword: '',
  status: null
});

const statusOptions = [
  { label: '全部', value: null },
  { label: '未开始', value: 0 },
  { label: '进行中', value: 1 },
  { label: '已结束', value: 2 }
];

const typeOptions = [
  { label: '满减', value: 1 },
  { label: '折扣', value: 2 },
  { label: '赠品', value: 3 },
  { label: '套餐', value: 4 },
  { label: '分销佣金', value: 5 }
];

const columns = [
  { title: 'ID', key: 'id', width: 80 },
  { title: '活动名称', key: 'name' },
  { title: '类型', key: 'type', width: 100 },
  { title: '状态', key: 'status', width: 100 },
  { title: '开始时间', key: 'start_time' },
  { title: '结束时间', key: 'end_time' },
  { title: '操作', key: 'actions', width: 150 }
];

const typeMap: Record<number, string> = { 1: '满减', 2: '折扣', 3: '赠品', 4: '套餐', 5: '分销佣金' };
const statusMap: Record<number, { text: string; type: 'info' | 'success' | 'warning' }> = {
  0: { text: '未开始', type: 'info' },
  1: { text: '进行中', type: 'success' },
  2: { text: '已结束', type: 'warning' }
};

const fetchList = async () => {
  loading.value = true;
  try {
    const res = await marketingApi.getList({
      page: page.value,
      size: size.value,
      keyword: searchForm.value.keyword,
      status: searchForm.value.status !== null ? searchForm.value.status : undefined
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
  searchForm.value = { keyword: '', status: null };
  handleSearch();
};

// ================= 表单 =================
const modalVisible = ref(false);
const modalTitle = ref('新增活动');
const submitLoading = ref(false);
const formRef = ref();

const formData = ref({
  id: 0,
  name: '',
  type: 1,
  timeRange: null as [number, number] | null,
  rules_str: '{}'
});

const rules = {
  name: { required: true, message: '请输入活动名称', trigger: 'blur' },
  type: { required: true, type: 'number', message: '请选择类型', trigger: 'change' },
  timeRange: { required: true, type: 'array', message: '请选择时间范围', trigger: 'change' }
};

const handleAdd = () => {
  modalTitle.value = '新增活动';
  formData.value = {
    id: 0,
    name: '',
    type: 1,
    timeRange: [Date.now(), Date.now() + 86400000 * 7],
    rules_str: '{\n  \n}'
  };
  modalVisible.value = true;
};

const handleEdit = (row: Campaign) => {
  modalTitle.value = '编辑活动';
  let rulesStr = '{}';
  try {
    rulesStr = JSON.stringify(row.rules, null, 2);
  } catch (e) {
    rulesStr = String(row.rules);
  }
  formData.value = {
    id: row.id,
    name: row.name,
    type: row.type,
    timeRange: [new Date(row.start_time).getTime(), new Date(row.end_time).getTime()],
    rules_str: rulesStr
  };
  modalVisible.value = true;
};

const handleDelete = async (id: number) => {
  try {
    await marketingApi.delete(id);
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

  let rulesObj = {};
  try {
    rulesObj = JSON.parse(formData.value.rules_str);
  } catch (e) {
    message.error('规则JSON格式错误');
    return;
  }

  submitLoading.value = true;
  try {
    const formatDate = (ts: number) => {
      const d = new Date(ts);
      const pad = (n: number) => n.toString().padStart(2, '0');
      return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
    };

    const payload = {
      name: formData.value.name,
      type: formData.value.type,
      start_time: formatDate(formData.value.timeRange![0]),
      end_time: formatDate(formData.value.timeRange![1]),
      rules: rulesObj
    };

    if (formData.value.id) {
      await marketingApi.update(formData.value.id, payload);
      message.success('更新成功');
    } else {
      await marketingApi.create(payload);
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

onMounted(() => {
  fetchList();
});
</script>

<template>
  <NSpace vertical size="large">
    <NCard>
      <NForm inline :model="searchForm" label-placement="left">
        <NFormItem label="活动名称">
          <NInput v-model:value="searchForm.keyword" placeholder="请输入活动名称" clearable />
        </NFormItem>
        <NFormItem label="状态">
          <NSelect v-model:value="searchForm.status" :options="statusOptions" style="width: 120px;" clearable />
        </NFormItem>
        <NFormItem>
          <NSpace>
            <NButton type="primary" @click="handleSearch">搜索</NButton>
            <NButton @click="resetSearch">重置</NButton>
            <NButton type="success" @click="handleAdd">新增活动</NButton>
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
        <template #cell(type)="{ row }">
          {{ typeMap[row.type] || '未知' }}
        </template>
        <template #cell(status)="{ row }">
          <NTag :type="(statusMap[row.status] || { type: 'default' }).type">
            {{ (statusMap[row.status] || { text: '未知' }).text }}
          </NTag>
        </template>
        <template #cell(actions)="{ row }">
          <NSpace>
            <NButton size="small" type="primary" @click="handleEdit(row)">编辑</NButton>
            <NButton size="small" type="error" @click="handleDelete(row.id)">删除</NButton>
          </NSpace>
        </template>
      </NDataTable>
    </NCard>

    <NModal v-model:show="modalVisible" preset="card" :title="modalTitle" style="width: 600px;">
      <NForm ref="formRef" :model="formData" :rules="rules" label-width="100" label-placement="left">
        <NFormItem label="活动名称" path="name">
          <NInput v-model:value="formData.name" placeholder="请输入活动名称" />
        </NFormItem>
        <NFormItem label="活动类型" path="type">
          <NSelect v-model:value="formData.type" :options="typeOptions" />
        </NFormItem>
        <NFormItem label="活动时间" path="timeRange">
          <NDatePicker v-model:value="formData.timeRange" type="datetimerange" clearable />
        </NFormItem>
        <NFormItem label="活动规则" path="rules_str">
          <NInput v-model:value="formData.rules_str" type="textarea" :rows="6" placeholder="请输入JSON格式规则" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="modalVisible = false">取消</NButton>
          <NButton type="primary" @click="submitForm" :loading="submitLoading">提交保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </NSpace>
</template>
