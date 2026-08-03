<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { GithubFilled, GoogleOutlined, LockOutlined } from '@ant-design/icons-vue'
import { login, loginTOTP, loginTelegram } from '@/api/auth'
import { useUserStore } from '@/stores/user'
import { useSiteStore } from '@/stores/site'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const siteStore = useSiteStore()
const loading = ref(false)

const mode = ref<'password' | 'totp'>('password')

const form = reactive({
  username: '',
  password: '',
  code: '',
})

const hasOAuth = computed(
  () =>
    siteStore.oauth.github || siteStore.oauth.google || siteStore.oauth.telegram.enabled,
)

function redirectAfterLogin() {
  const redirect = route.query.redirect as string
  router.push(redirect && redirect.startsWith('/') ? redirect : '/')
}

async function onSubmit() {
  if (!form.username) {
    message.warning('请填写用户名')
    return
  }
  loading.value = true
  try {
    const res =
      mode.value === 'password'
        ? await login({ username: form.username, password: form.password })
        : await loginTOTP(form.username, form.code.trim())
    userStore.setToken(res.token)
    userStore.setUser(res.user)
    message.success('登录成功')
    redirectAfterLogin()
  } finally {
    loading.value = false
  }
}

function oauthLogin(provider: 'github' | 'google') {
  window.location.href = `/api/auth/oauth/${provider}`
}

// Telegram 登录组件：动态注入官方脚本，回调后用载荷换 token
const telegramSlot = ref<HTMLElement | null>(null)

function mountTelegramWidget() {
  if (!siteStore.oauth.telegram.enabled || !telegramSlot.value) return
  ;(window as any).onTelegramAuth = async (user: Record<string, unknown>) => {
    try {
      const res = await loginTelegram(user)
      userStore.setToken(res.token)
      await userStore.loadUser()
      message.success('登录成功')
      redirectAfterLogin()
    } catch {
      // 错误提示由拦截器统一弹出
    }
  }
  const script = document.createElement('script')
  script.src = 'https://telegram.org/js/telegram-widget.js?22'
  script.async = true
  script.setAttribute('data-telegram-login', siteStore.oauth.telegram.bot)
  script.setAttribute('data-size', 'large')
  script.setAttribute('data-onauth', 'onTelegramAuth(user)')
  script.setAttribute('data-request-access', 'write')
  telegramSlot.value.appendChild(script)
}

onMounted(async () => {
  await siteStore.load()
  mountTelegramWidget()
})
</script>

<template>
  <div class="auth-page">
    <div class="auth-shell">
      <div class="auth-heading">
        <div class="auth-mark"><LockOutlined /></div>
        <div class="auth-kicker">欢迎回来</div>
        <h1>登录{{ siteStore.name }}</h1>
        <p>继续参与你关心的话题。</p>
      </div>
      <a-card class="auth-card" :bordered="true">
      <a-tabs v-model:active-key="mode" centered>
        <a-tab-pane key="password" tab="密码登录" />
        <a-tab-pane key="totp" tab="验证码登录" />
      </a-tabs>

      <a-form layout="vertical" :model="form" @finish="onSubmit">
        <a-form-item label="用户名" name="username">
          <a-input v-model:value="form.username" placeholder="请输入用户名" autocomplete="username" />
        </a-form-item>

        <a-form-item v-if="mode === 'password'" label="密码" name="password">
          <a-input-password
            v-model:value="form.password"
            placeholder="请输入密码"
            autocomplete="current-password"
          />
        </a-form-item>

        <a-form-item v-else name="code">
          <template #label>动态验证码（验证器 App 中 6 位数字）</template>
          <a-input
            v-model:value="form.code"
            placeholder="000000"
            :maxlength="6"
            style="letter-spacing: 4px; font-family: Consolas, monospace"
          />
          <div class="totp-hint">需先在「设置 → 二步验证」中绑定验证器</div>
        </a-form-item>

      <a-button type="primary" html-type="submit" block :loading="loading">
        <LockOutlined /> 登录
      </a-button>
      </a-form>

      <template v-if="hasOAuth">
        <a-divider style="font-size: 12px; color: #999">或使用第三方账号登录</a-divider>
        <div class="oauth-row">
          <a-button v-if="siteStore.oauth.github" block @click="oauthLogin('github')">
            <GithubFilled class="oauth-icon" /> 使用 GitHub 登录
          </a-button>
          <a-button v-if="siteStore.oauth.google" block @click="oauthLogin('google')">
            <GoogleOutlined class="oauth-icon" /> 使用 Google 登录
          </a-button>
          <div
            v-if="siteStore.oauth.telegram.enabled"
            ref="telegramSlot"
            class="telegram-slot"
          />
        </div>
      </template>

      <div class="auth-footer">
        还没有账号？<router-link to="/register">立即注册</router-link>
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

.auth-footer {
  margin-top: 16px;
  text-align: center;
}

.totp-hint {
  margin-top: 4px;
  font-size: 12px;
  color: var(--ant-color-text-tertiary, #999);
}

.oauth-row {
  display: flex;
  flex-direction: column;
  gap: 8px;

  .oauth-icon {
    margin-right: 4px;
    font-size: 16px;
  }
}

.telegram-slot {
  display: flex;
  justify-content: center;
  min-height: 40px;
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
