<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import {
  NForm,
  NFormItem,
  NInput,
  NSelect,
  NSwitch,
  NButton,
  NSpace,
  useMessage,
  NIcon
} from 'naive-ui'
import { ArrowBack, Save } from '@vicons/ionicons5'
import { useRouter, useRoute } from 'vue-router'
import { dealerApi } from '@shared/api'

const router = useRouter()
const route = useRoute()
const message = useMessage()

const isEdit = computed(() => !!route.params.id)
const title = computed(() => isEdit.value ? '编辑经销商' : '新增经销商')

const form = ref({
  name: '',
  short_name: '',
  contact: '',
  phone: '',
  email: '',
  address: '',
  province: '',
  city: '',
  district: '',
  level: 1,
  status: 1
})

const levelOptions = [
  { label: '一级', value: 1 },
  { label: '二级', value: 2 },
  { label: '三级', value: 3 }
]

const handleSubmit = () => {
  if (!form.value.name) {
    message.error('请输入经销商名称')
    return
  }

  const data = {
    name: form.value.name,
    short_name: form.value.short_name,
    contact: form.value.contact,
    phone: form.value.phone,
    email: form.value.email,
    address: form.value.address,
    province: form.value.province,
    city: form.value.city,
    district: form.value.district,
    level: form.value.level,
    status: form.value.status
  }

  if (isEdit.value) {
    dealerApi.update(Number(route.params.id), data).then((res) => {
      if (res.code === 200) {
        message.success('更新成功')
        router.push('/dealer')
      } else {
        message.error(res.msg)
      }
    })
  } else {
    dealerApi.create(data).then((res) => {
      if (res.code === 200) {
        message.success('创建成功')
        router.push('/dealer')
      } else {
        message.error(res.msg)
      }
    })
  }
}

const handleCancel = () => {
  router.push('/dealer')
}

onMounted(() => {
  if (isEdit.value) {
    dealerApi.info(Number(route.params.id)).then((res) => {
      if (res.code === 200) {
        const dealer = res.data
        form.value = {
          name: dealer.name,
          short_name: dealer.short_name,
          contact: dealer.contact,
          phone: dealer.phone,
          email: dealer.email,
          address: dealer.address,
          province: dealer.province,
          city: dealer.city,
          district: dealer.district,
          level: dealer.level,
          status: dealer.status
        }
      }
    })
  }
})
</script>

<template>
  <div class="page-container">
    <div class="bg-white rounded-lg shadow-sm p-6">
      <div class="flex items-center mb-6">
        <NButton text @click="router.push('/dealer')">
          <NIcon :component="ArrowBack" />
        </NButton>
        <span class="text-lg font-bold ml-2">{{ title }}</span>
      </div>

      <NForm :model="form" class="max-w-2xl">
        <NFormItem label="经销商名称" label-placement="left" required>
          <NInput v-model:value="form.name" placeholder="请输入经销商名称" class="w-full" />
        </NFormItem>

        <NFormItem label="简称" label-placement="left">
          <NInput v-model:value="form.short_name" placeholder="请输入简称" class="w-full" />
        </NFormItem>

        <NFormItem label="联系人" label-placement="left">
          <NInput v-model:value="form.contact" placeholder="请输入联系人" class="w-full" />
        </NFormItem>

        <NFormItem label="联系电话" label-placement="left">
          <NInput v-model:value="form.phone" placeholder="请输入联系电话" class="w-full" />
        </NFormItem>

        <NFormItem label="邮箱" label-placement="left">
          <NInput v-model:value="form.email" placeholder="请输入邮箱" class="w-full" />
        </NFormItem>

        <NFormItem label="省份" label-placement="left">
          <NInput v-model:value="form.province" placeholder="请输入省份" class="w-full" />
        </NFormItem>

        <NFormItem label="城市" label-placement="left">
          <NInput v-model:value="form.city" placeholder="请输入城市" class="w-full" />
        </NFormItem>

        <NFormItem label="区县" label-placement="left">
          <NInput v-model:value="form.district" placeholder="请输入区县" class="w-full" />
        </NFormItem>

        <NFormItem label="详细地址" label-placement="left">
          <NInput v-model:value="form.address" placeholder="请输入详细地址" class="w-full" />
        </NFormItem>

        <NFormItem label="级别" label-placement="left">
          <NSelect
            v-model:value="form.level"
            :options="levelOptions"
            placeholder="请选择级别"
            class="w-full"
          />
        </NFormItem>

        <NFormItem label="状态" label-placement="left">
          <NSwitch v-model:value="form.status" :checked-value="1" :unchecked-value="0" />
        </NFormItem>

        <NSpace class="mt-6">
          <NButton @click="handleCancel">取消</NButton>
          <NButton type="primary" @click="handleSubmit">
            <template #icon>
              <NIcon :component="Save" />
            </template>
            保存
          </NButton>
        </NSpace>
      </NForm>
    </div>
  </div>
</template>
