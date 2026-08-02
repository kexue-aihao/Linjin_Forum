<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { message } from 'ant-design-vue'
import {
  fetchAdminSettings,
  sendTestMail,
  updateSiteSettings,
  type SiteSettings,
} from '@/api/admin'
import { useSiteStore } from '@/stores/site'

const siteStore = useSiteStore()
const loading = ref(true)

const s = reactive<SiteSettings>({
  site_name: '',
  external_url: '',
  smtp_host: '',
  smtp_port: '465',
  smtp_user: '',
  smtp_pass: '',
  smtp_from: '',
  smtp_tls: 'ssl',
  email_verify: 'false',
  oauth_github_client_id: '',
  oauth_github_client_secret: '',
  oauth_google_client_id: '',
  oauth_google_client_secret: '',
  telegram_bot_token: '',
  telegram_bot_name: '',
})

const savingBasic = ref(false)
const savingMail = ref(false)
const savingOAuth = ref(false)
const testTo = ref('')
const testing = ref(false)

function callbackURL(provider: string) {
  const base = s.external_url.trim().replace(/\/+$/, '')
  return `${base || 'https://<你的域名>'}/api/auth/oauth/${provider}/callback`
}

async function saveBasic() {
  const name = s.site_name.trim()
  if (!name) {
    message.warning('站点名称不能为空')
    return
  }
  savingBasic.value = true
  try {
    await updateSiteSettings({ site_name: name, external_url: s.external_url.trim() })
    siteStore.setName(name)
    message.success('已保存，全站生效')
  } finally {
    savingBasic.value = false
  }
}

async function saveMail() {
  savingMail.value = true
  try {
    await updateSiteSettings({
      smtp_host: s.smtp_host.trim(),
      smtp_port: s.smtp_port.trim(),
      smtp_user: s.smtp_user.trim(),
      smtp_pass: s.smtp_pass,
      smtp_from: s.smtp_from.trim(),
      smtp_tls: s.smtp_tls,
      email_verify: s.email_verify,
    })
    message.success('邮件配置已保存')
  } finally {
    savingMail.value = false
  }
}

async function onTestMail() {
  const to = testTo.value.trim()
  if (!to || !to.includes('@')) {
    message.warning('请填写测试收件邮箱')
    return
  }
  testing.value = true
  try {
    await sendTestMail(to)
    message.success('测试邮件已发出，请查收（若未收到请检查垃圾箱与配置）')
  } finally {
    testing.value = false
  }
}

async function saveOAuth() {
  savingOAuth.value = true
  try {
    await updateSiteSettings({
      external_url: s.external_url.trim(),
      oauth_github_client_id: s.oauth_github_client_id.trim(),
      oauth_github_client_secret: s.oauth_github_client_secret.trim(),
      oauth_google_client_id: s.oauth_google_client_id.trim(),
      oauth_google_client_secret: s.oauth_google_client_secret.trim(),
      telegram_bot_token: s.telegram_bot_token.trim(),
      telegram_bot_name: s.telegram_bot_name.trim(),
    })
    message.success('第三方登录配置已保存，登录页即时生效')
  } finally {
    savingOAuth.value = false
  }
}

onMounted(async () => {
  try {
    Object.assign(s, await fetchAdminSettings())
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <a-spin :spinning="loading">
    <div class="site-settings">
      <a-card title="基本设置">
        <a-form layout="vertical" class="form">
          <a-form-item label="站点名称" required>
            <a-input v-model:value="s.site_name" :maxlength="64" show-count placeholder="如：麟烬论坛" />
            <div class="hint">生效范围：浏览器标题、页头、登录/注册页、二步验证发行方名称、邮件署名。</div>
          </a-form-item>
          <a-form-item label="站点对外地址">
            <a-input v-model:value="s.external_url" placeholder="https://bbs.example.com" />
            <div class="hint">
              用于拼接 OAuth 回调地址与邮件中的链接；使用第三方登录时必填（含 http:// 或 https:// 前缀）。
            </div>
          </a-form-item>
          <a-button type="primary" :loading="savingBasic" @click="saveBasic">保存基本设置</a-button>
        </a-form>
      </a-card>

      <a-card title="邮件服务（SMTP）与注册验证">
        <a-form layout="vertical" class="form">
          <div class="grid-2">
            <a-form-item label="SMTP 服务器">
              <a-input v-model:value="s.smtp_host" placeholder="如 smtp.qq.com / smtp.163.com" />
            </a-form-item>
            <a-form-item label="端口">
              <a-input v-model:value="s.smtp_port" placeholder="465" />
            </a-form-item>
          </div>
          <div class="grid-2">
            <a-form-item label="加密方式">
              <a-select
                v-model:value="s.smtp_tls"
                :options="[
                  { label: 'SSL（端口 465，最常用）', value: 'ssl' },
                  { label: 'STARTTLS（端口 587）', value: 'starttls' },
                  { label: '不加密（内网中继）', value: 'none' },
                ]"
              />
            </a-form-item>
            <a-form-item label="发件人地址">
              <a-input v-model:value="s.smtp_from" placeholder="noreply@example.com" />
            </a-form-item>
          </div>
          <div class="grid-2">
            <a-form-item label="SMTP 账号（留空则不认证）">
              <a-input v-model:value="s.smtp_user" placeholder="通常与发件地址相同" />
            </a-form-item>
            <a-form-item label="SMTP 密码 / 授权码">
              <a-input-password v-model:value="s.smtp_pass" placeholder="QQ/163 邮箱请使用授权码" />
            </a-form-item>
          </div>
          <a-form-item>
            <a-space align="center">
              <a-switch
                :checked="s.email_verify === 'true'"
                @change="(v: boolean) => (s.email_verify = v ? 'true' : 'false')"
              />
              <span>注册需要邮箱验证码</span>
            </a-space>
            <div class="hint">开启后新用户注册时必须获取并填写邮箱验证码；请先配置并测试 SMTP 再开启。</div>
          </a-form-item>
          <a-space wrap>
            <a-button type="primary" :loading="savingMail" @click="saveMail">保存邮件配置</a-button>
            <a-input v-model:value="testTo" placeholder="测试收件邮箱" style="width: 220px" />
            <a-button :loading="testing" @click="onTestMail">发送测试邮件</a-button>
          </a-space>
        </a-form>
      </a-card>

      <a-card title="第三方登录（OAuth）">
        <a-typography-paragraph type="secondary">
          填写对应平台的凭据后保存即启用，登录页自动出现按钮；清空并保存即停用。
          需要先在「基本设置」填写站点对外地址。
        </a-typography-paragraph>
        <a-form layout="vertical" class="form">
          <a-divider orientation="left" plain>GitHub</a-divider>
          <div class="hint cb">
            回调地址（创建 GitHub OAuth App 时填写）：<code>{{ callbackURL('github') }}</code>
          </div>
          <div class="grid-2">
            <a-form-item label="Client ID">
              <a-input v-model:value="s.oauth_github_client_id" />
            </a-form-item>
            <a-form-item label="Client Secret">
              <a-input-password v-model:value="s.oauth_github_client_secret" />
            </a-form-item>
          </div>

          <a-divider orientation="left" plain>Google</a-divider>
          <div class="hint cb">
            回调地址（Google Cloud OAuth 凭据「已获授权的重定向 URI」）：<code>{{ callbackURL('google') }}</code>
          </div>
          <div class="grid-2">
            <a-form-item label="Client ID">
              <a-input v-model:value="s.oauth_google_client_id" />
            </a-form-item>
            <a-form-item label="Client Secret">
              <a-input-password v-model:value="s.oauth_google_client_secret" />
            </a-form-item>
          </div>

          <a-divider orientation="left" plain>Telegram</a-divider>
          <div class="hint cb">
            通过 @BotFather 创建 Bot 获取 Token，并用 /setdomain 将站点域名绑定到该 Bot。
          </div>
          <div class="grid-2">
            <a-form-item label="Bot Token">
              <a-input-password v-model:value="s.telegram_bot_token" placeholder="123456:ABC-DEF…" />
            </a-form-item>
            <a-form-item label="Bot 用户名（不带 @）">
              <a-input v-model:value="s.telegram_bot_name" placeholder="my_forum_bot" />
            </a-form-item>
          </div>

          <a-button type="primary" :loading="savingOAuth" @click="saveOAuth">保存第三方登录配置</a-button>
        </a-form>
      </a-card>
    </div>
  </a-spin>
</template>

<style scoped lang="scss">
.site-settings {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form {
  max-width: 720px;
}

.grid-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;

  @media (max-width: 640px) {
    grid-template-columns: 1fr;
  }
}

.hint {
  margin-top: 6px;
  font-size: 12.5px;
  color: var(--ant-color-text-tertiary, #999);

  &.cb {
    margin: 0 0 8px;

    code {
      user-select: all;
      background: var(--ant-color-fill-quaternary, #f5f5f5);
      padding: 1px 6px;
      border-radius: 4px;
      word-break: break-all;
    }
  }
}
</style>
