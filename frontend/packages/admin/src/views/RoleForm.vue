<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import {
  NForm,
  NFormItem,
  NInput,
  NTextarea,
  NSwitch,
  NButton,
  NSpace,
  useMessage,
  NIcon
} from 'naive-ui'
import { ArrowBack, Save } from '@vicons/ionicons5'
import { useRouter, useRoute } from 'vue-router'
import { roleApi } from '@shared/api'

const router = useRouter()
const route = useRoute()
const message = useMessage()

const isEdit = computed(() => !!route.params.id)
const title = computed(() => isEdit.value ? '编辑角色' : '新增角色')

const form = ref({
  name: '',
  description: '',
  status: 1
})

const handleSubmit = () => {
  if (!form.value.name) {
    message.error('请输入角色名称')
    return
  }

  const data = {
    name: form.value.name,
    description: form.value.description,
    status: form.value.status
  }

  if (isEdit.value) {
    roleApi.update(Number(route.params.id), data).then((res) => {
      if (res.code === 200) {
        message.success('更新成功')
        router.push('/role')
      } else {
        message.error(res.msg)
      }
    })
  } else {
    roleApi.create(data.name, data.description, data.status).then((res) => {
      if (res.code === 200) {
        message.success('创建成功')
        router.push('/role')
      } else {
        message.error(res.msg)
      }
    })
  }
}

onMounted(() => {
  if (isEdit.value) {
    roleApi.info(Number(route.params.id)).then((res) => {
      if (res.code === 200) {
        const role = res.data
        form.value = {
          name: role.name,
          description: role.description,
          status: role.status
        }
      }
    })
  }
})
</script>

<template>
  <div class="bg-white rounded-lg shadow-sm p-6">
    <div class="flex items-center mb-6">
      <NButton text @click="router.push('/role')">
        <NIcon :component="ArrowBack" />
      </NButton>
      <span class="text-lg font-bold ml-2">{{ title }}</span>
    </div>
    
    <NForm>
      <NFormItem label="角色名称" required>
        <NInput v-model:value="form.name" placeholder="请输入角色名称" />
      </NFormItem>
      
      <NFormItem label="描述">
        <NTextarea v-model:value="form.description" placeholder="请输入角色描述" />
      </NFormItem>
      
      <NFormItem label="状态">
        <NSwitch v-model:value="form.status" :checked-value="1" :unchecked-value="0" />
      </NFormItem>
      
      <NSpace class="mt-6">
        <NButton type="primary" @click="handleSubmit">
          <NIcon :component="Save" />
          保存
        </NButton>
        <NButton @click="router.push('/role')">取消</NButton>
      </NSpace>
    </NForm>
  </div>
</template>
