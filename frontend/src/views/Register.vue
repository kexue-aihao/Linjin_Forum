<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { KeyOutlined, UserAddOutlined } from '@ant-design/icons-vue'
import { register, sendEmailCode } from '@/api/auth'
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
  emailCode: '',
})

// ---- 邮箱验证码（站点开启邮箱验证时显示）----
const codeSending = ref(false)
const codeCooldown = ref(0)
let cooldownTimer: number | undefined

async function onSendCode() {
  const email = form.email.trim()
  if (!email || !email.includes('@')) {
    message.warning('请先填写有效的邮箱地址')
    return
  }
  codeSending.value = true
  try {
    await sendEmailCode(email)
    message.success('验证码已发送，请查收邮件（10 分钟内有效）')
    codeCooldown.value = 60
    cooldownTimer = window.setInterval(() => {
      codeCooldown.value--
      if (codeCooldown.value <= 0 && cooldownTimer) window.clearInterval(cooldownTimer)
    }, 1000)
  } finally {
    codeSending.value = false
  }
}

onMounted(() => siteStore.load())
onBeforeUnmount(() => {
  if (cooldownTimer) window.clearInterval(cooldownTimer)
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
  if (siteStore.emailVerify && !form.emailCode.trim()) {
    message.warning('请填写邮箱验证码')
    return
  }
  loading.value = true
  try {
    const res = await register({
      username: form.username,
      email: form.email,
      password: form.password,
      email_code: siteStore.emailVerify ? form.emailCode.trim() : undefined,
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
    <div class="auth-shell">
      <div class="auth-heading">
        <div class="auth-mark"><UserAddOutlined /></div>
        <div class="auth-kicker">加入社区</div>
        <h1>注册{{ siteStore.name }}</h1>
        <p>创建账号，开始参与讨论。</p>
      </div>
      <a-card class="auth-card" :bordered="true">
      <a-form layout="vertical" :model="form" @finish="onSubmit">
        <a-form-item label="用户名" name="username">
          <a-input v-model:value="form.username" placeholder="2-20 位字符" autocomplete="username" />
        </a-form-item>
        <a-form-item label="邮箱" name="email">
          <a-input v-model:value="form.email" placeholder="用于找回密码" autocomplete="email" />
        </a-form-item>
        <a-form-item v-if="siteStore.emailVerify" label="邮箱验证码" name="emailCode">
          <div class="code-row">
            <a-input v-model:value="form.emailCode" placeholder="6 位数字验证码" :maxlength="6" />
            <a-button
              :loading="codeSending"
              :disabled="codeCooldown > 0"
              @click="onSendCode"
            >{{ codeCooldown > 0 ? `${codeCooldown}s 后重发` : '获取验证码' }}</a-button>
          </div>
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

        <a-button block class="generate-button" @click="onGenerate">
          <KeyOutlined /> 生成安全密码
        </a-button>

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

        <a-button type="primary" html-type="submit" block :loading="loading">
          <UserAddOutlined /> 注册
        </a-button>
      </a-form>
      <div class="auth-footer">
        已有账号？<router-link to="/login">直接登录</router-link>
      </div>
      </a-card>
    </div>
  </div>
</template>

<style scoped lang="scss">
.auth-page {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: calc(100vh - 58px);
  padding: 40px 24px;
  background: var(--page-bg);
}

.auth-shell {
  width: 100%;
  max-width: 420px;
}

.auth-heading {
  margin-bottom: 18px;
  text-align: center;

  .auth-mark {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    margin-bottom: 12px;
    border: 1px solid var(--ant-color-border);
    border-radius: 50%;
    color: var(--ant-color-primary);
    background: var(--ant-color-bg-container);
  }

  .auth-kicker {
    color: var(--ant-color-primary);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.08em;
  }

  h1 {
    margin: 6px 0 4px;
    font-size: 25px;
    line-height: 1.25;
  }

  p {
    margin: 0;
    color: var(--ant-color-text-secondary);
    font-size: 14px;
  }
}

.auth-card {
  width: 100%;

  :deep(.ant-card-body) {
    padding: 24px;
  }
}

.generate-button {
  margin-bottom: 12px;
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

.code-row {
  display: flex;
  gap: 8px;

  :deep(.ant-input) {
    flex: 1;
  }
}

@media (max-width: 480px) {
  .auth-page {
    align-items: flex-start;
    padding: 28px 12px 32px;
  }

  .auth-card :deep(.ant-card-body) {
    padding: 18px 16px;
  }
}
</style>
