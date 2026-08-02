<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { register } from '@/api/auth'
import { useUserStore } from '@/stores/user'
import { useSiteStore } from '@/stores/site'
import { generateSecurePassword, validatePasswordClient } from '@/utils/password'

const router = useRouter()
const userStore = useUserStore()
const siteStore = useSiteStore()
const loading = ref(false)

const form = reactive({
  username: '',
  email: '',
  password: '',
  confirm: '',
})

const generated = ref('')

function onGenerate() {
  const pw = generateSecurePassword()
  form.password = pw
  form.confirm = pw
  generated.value = pw
  message.success('已生成 64 位安全密码并自动填入，请务必复制保存')
}

async function onSubmit() {
  if (!form.username || !form.email || !form.password) {
    message.warning('请填写完整注册信息')
    return
  }
  const pwErr = validatePasswordClient(form.password)
  if (pwErr) {
    message.warning(pwErr)
    return
  }
  if (form.password !== form.confirm) {
    message.warning('两次输入的密码不一致')
    return
  }
  loading.value = true
  try {
    const res = await register({
      username: form.username,
      email: form.email,
      password: form.password,
    })
    userStore.setToken(res.token)
    userStore.setUser(res.user)
    message.success(`注册成功，欢迎加入${siteStore.name}`)
    router.push('/')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <a-card class="auth-card" :title="`注册${siteStore.name}`">
      <a-form layout="vertical" :model="form" @finish="onSubmit">
        <a-form-item label="用户名" name="username">
          <a-input v-model:value="form.username" placeholder="2-20 位字符" autocomplete="username" />
        </a-form-item>
        <a-form-item label="邮箱" name="email">
          <a-input v-model:value="form.email" placeholder="用于找回密码" autocomplete="email" />
        </a-form-item>
        <a-form-item name="password">
          <template #label>
            <span>密码（至少 64 位随机字符）</span>
          </template>
          <a-input-password
            v-model:value="form.password"
            placeholder="建议使用下方按钮生成"
            autocomplete="new-password"
          />
        </a-form-item>
        <a-form-item label="确认密码" name="confirm">
          <a-input-password v-model:value="form.confirm" placeholder="再次输入密码" autocomplete="new-password" />
        </a-form-item>

        <a-button block style="margin-bottom: 12px" @click="onGenerate">🎲 生成安全密码</a-button>

        <a-alert v-if="generated" type="warning" show-icon style="margin-bottom: 12px">
          <template #message>请复制并妥善保存该密码（关闭页面后无法找回）</template>
          <template #description>
            <a-typography-paragraph
              :copyable="{ text: generated }"
              class="generated-pw"
              style="margin-bottom: 0"
            >{{ generated }}</a-typography-paragraph>
          </template>
        </a-alert>

        <a-button type="primary" html-type="submit" block :loading="loading">注 册</a-button>
      </a-form>
      <div class="auth-footer">
        已有账号？<router-link to="/login">直接登录</router-link>
      </div>
    </a-card>
  </div>
</template>

<style scoped lang="scss">
.auth-page {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  padding: 24px;
}

.auth-card {
  width: 100%;
  max-width: 400px;
}

.auth-footer {
  margin-top: 16px;
  text-align: center;
}

.generated-pw {
  font-family: 'SFMono-Regular', Consolas, Menlo, monospace;
  font-size: 12px;
  word-break: break-all;
}
</style>
