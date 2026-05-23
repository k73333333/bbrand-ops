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
import { userApi, roleApi } from '@shared/api'

const router = useRouter()
const route = useRoute()
const message = useMessage()

const isEdit = computed(() => !!route.params.id)
const title = computed(() => isEdit.value ? '编辑用户' : '新增用户')

const form = ref({
  username: '',
  password: '',
  email: '',
  phone: '',
  role_id: 0,
  status: 1
})

const roles = ref<{ label: string; value: number }[]>([])

const handleSubmit = () => {
  if (!form.value.username) {
    message.error('请输入用户名')
    return
  }
  
  if (!isEdit.value && !form.value.password) {
    message.error('请输入密码')
    return
  }

  const data: Record<string, unknown> = {
    username: form.value.username,
    email: form.value.email,
    phone: form.value.phone,
    role_id: form.value.role_id,
    status: form.value.status
  }

  if (form.value.password) {
    data.password = form.value.password
  }

  if (isEdit.value) {
    userApi.update(Number(route.params.id), data).then((res) => {
      if (res.code === 200) {
        message.success('更新成功')
        router.push('/user')
      } else {
        message.error(res.msg)
      }
    })
  } else {
    userApi.create(data as { username: string; password: string; email?: string; phone?: string; role_id?: number; status?: number }).then((res) => {
      if (res.code === 200) {
        message.success('创建成功')
        router.push('/user')
      } else {
        message.error(res.msg)
      }
    })
  }
}

onMounted(() => {
  roleApi.list().then((res) => {
    if (res.code === 200) {
      roles.value = res.data.map((role: { id: number; name: string }) => ({
        label: role.name,
        value: role.id
      }))
    }
  })

  if (isEdit.value) {
    userApi.info(Number(route.params.id)).then((res) => {
      if (res.code === 200) {
        const user = res.data
        form.value = {
          username: user.username,
          password: '',
          email: user.email,
          phone: user.phone,
          role_id: user.role_id,
          status: user.status
        }
      }
    })
  }
})
</script>

<template>
  <div class="bg-white rounded-lg shadow-sm p-6">
    <div class="flex items-center mb-6">
      <NButton text @click="router.push('/user')">
        <NIcon :component="ArrowBack" />
      </NButton>
      <span class="text-lg font-bold ml-2">{{ title }}</span>
    </div>
    
    <NForm>
      <NFormItem label="用户名" required>
        <NInput v-model:value="form.username" placeholder="请输入用户名" />
      </NFormItem>
      
      <NFormItem :label="isEdit ? '新密码（不填则不修改）' : '密码'" :required="!isEdit">
        <NInput v-model:value="form.password" type="password" placeholder="请输入密码" />
      </NFormItem>
      
      <NFormItem label="邮箱">
        <NInput v-model:value="form.email" placeholder="请输入邮箱" />
      </NFormItem>
      
      <NFormItem label="手机号">
        <NInput v-model:value="form.phone" placeholder="请输入手机号" />
      </NFormItem>
      
      <NFormItem label="角色">
        <NSelect
          v-model:value="form.role_id"
          :options="roles"
          placeholder="请选择角色"
        />
      </NFormItem>
      
      <NFormItem label="状态">
        <NSwitch v-model:value="form.status" :checked-value="1" :unchecked-value="0" />
      </NFormItem>
      
      <NSpace class="mt-6">
        <NButton type="primary" @click="handleSubmit">
          <NIcon :component="Save" />
          保存
        </NButton>
        <NButton @click="router.push('/user')">取消</NButton>
      </NSpace>
    </NForm>
  </div>
</template>
