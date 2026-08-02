<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import QRCode from 'qrcode'
import { useUserStore } from '@/stores/user'
import { updatePassword, updateProfile } from '@/api/social'
import { totpConfirm, totpDisable, totpSetup, type TOTPSetup } from '@/api/auth'
import { generateSecurePassword, validatePasswordClient } from '@/utils/password'

const router = useRouter()
const userStore = useUserStore()

const profile = reactive({ nickname: '', avatar: '', bio: '' })
const savingProfile = ref(false)

const pwd = reactive({ old_password: '', new_password: '', confirm: '' })
const savingPwd = ref(false)
const generatedPwd = ref('')

function onGeneratePwd() {
  const pw = generateSecurePassword()
  pwd.new_password = pw
  pwd.confirm = pw
  generatedPwd.value = pw
  message.success('已生成 64 位安全密码并自动填入，请务必复制保存')
}

async function saveProfile() {
  if (!profile.nickname.trim()) {
    message.warning('昵称不能为空')
    return
  }
  savingProfile.value = true
  try {
    const u = await updateProfile({
      nickname: profile.nickname.trim(),
      avatar: profile.avatar.trim(),
      bio: profile.bio.trim(),
    })
    userStore.setUser(u)
    message.success('资料已保存')
  } finally {
    savingProfile.value = false
  }
}

async function savePassword() {
  if (!pwd.old_password || !pwd.new_password) {
    message.warning('请填写完整')
    return
  }
  const pwErr = validatePasswordClient(pwd.new_password)
  if (pwErr) {
    message.warning(pwErr)
    return
  }
  if (pwd.new_password !== pwd.confirm) {
    message.warning('两次输入的新密码不一致')
    return
  }
  savingPwd.value = true
  try {
    await updatePassword(pwd.old_password, pwd.new_password)
    message.success('密码已修改，请重新登录')
    userStore.logout()
    router.push('/login')
  } finally {
    savingPwd.value = false
  }
}

// ---- 二步验证（TOTP）----
const totpEnabled = computed(() => !!userStore.user?.totp_enabled)
const totpInfo = ref<TOTPSetup | null>(null)
const totpQR = ref('')
const totpCode = ref('')
const totpBusy = ref(false)
const disableCode = ref('')

async function startTOTPSetup() {
  totpBusy.value = true
  try {
    totpInfo.value = await totpSetup()
    await nextTick()
    totpQR.value = await QRCode.toDataURL(totpInfo.value.url, { width: 220, margin: 1 })
  } finally {
    totpBusy.value = false
  }
}

async function confirmTOTP() {
  const code = totpCode.value.trim()
  if (!/^\d{6}$/.test(code)) {
    message.warning('请输入验证器上的 6 位数字验证码')
    return
  }
  totpBusy.value = true
  try {
    await totpConfirm(code)
    message.success('二步验证已启用，现在可以在登录页使用「验证码登录」免密登录')
    totpInfo.value = null
    totpCode.value = ''
    await userStore.loadUser()
  } finally {
    totpBusy.value = false
  }
}

async function doDisableTOTP() {
  const code = disableCode.value.trim()
  if (!/^\d{6}$/.test(code)) {
    message.warning('请输入验证器上的 6 位数字验证码')
    return
  }
  totpBusy.value = true
  try {
    await totpDisable(code)
    message.success('二步验证已解绑')
    disableCode.value = ''
    await userStore.loadUser()
  } finally {
    totpBusy.value = false
  }
}

onMounted(async () => {
  await userStore.loadUser()
  if (!userStore.user) {
    router.replace({ name: 'login', query: { redirect: '/settings' } })
    return
  }
  profile.nickname = userStore.user.nickname || ''
  profile.avatar = userStore.user.avatar || ''
  profile.bio = userStore.user.bio || ''
})
</script>

<template>
  <div class="settings">
    <a-card title="个人资料">
      <a-form layout="vertical" style="max-width: 480px">
        <a-form-item label="昵称">
          <a-input v-model:value="profile.nickname" :maxlength="64" show-count />
        </a-form-item>
        <a-form-item label="头像 URL">
          <a-input v-model:value="profile.avatar" placeholder="https://…（留空使用默认头像）" />
        </a-form-item>
        <a-form-item label="个人签名">
          <a-textarea v-model:value="profile.bio" :maxlength="500" show-count :rows="3" />
        </a-form-item>
        <a-button type="primary" :loading="savingProfile" @click="saveProfile">保存资料</a-button>
      </a-form>
    </a-card>

    <a-card title="二步验证（TOTP）">
      <template #extra>
        <a-tag :color="totpEnabled ? 'green' : undefined">
          {{ totpEnabled ? '已启用' : '未启用' }}
        </a-tag>
      </template>

      <!-- 已启用：解绑 -->
      <template v-if="totpEnabled">
        <a-typography-paragraph type="secondary">
          已绑定验证器，登录页可选择「验证码登录」用 6 位动态码免密登录。
          解绑需输入当前验证码：
        </a-typography-paragraph>
        <a-space>
          <a-input
            v-model:value="disableCode"
            placeholder="000000"
            :maxlength="6"
            style="width: 140px; letter-spacing: 3px; font-family: Consolas, monospace"
          />
          <a-popconfirm title="解绑后将无法使用验证码登录，确定？" @confirm="doDisableTOTP">
            <a-button danger :loading="totpBusy">解绑</a-button>
          </a-popconfirm>
        </a-space>
      </template>

      <!-- 未启用：绑定流程 -->
      <template v-else>
        <template v-if="!totpInfo">
          <a-typography-paragraph type="secondary">
            绑定后可用 Google Authenticator、Microsoft Authenticator 等验证器 App
            生成的 6 位动态码<b>免密码登录</b>。
          </a-typography-paragraph>
          <a-button type="primary" :loading="totpBusy" @click="startTOTPSetup">开始绑定</a-button>
        </template>

        <template v-else>
          <div class="totp-setup">
            <div class="qr-box">
              <img v-if="totpQR" :src="totpQR" alt="TOTP 二维码" />
              <div class="qr-caption">验证器 App 扫码添加</div>
            </div>
            <div class="manual-box">
              <a-typography-paragraph type="secondary" style="margin-bottom: 8px">
                无法扫码？在验证器中选择「手动输入」并填写：
              </a-typography-paragraph>
              <a-descriptions :column="1" size="small" bordered>
                <a-descriptions-item label="发行方（论坛）">{{ totpInfo.issuer }}</a-descriptions-item>
                <a-descriptions-item label="账户">{{ totpInfo.account }}</a-descriptions-item>
                <a-descriptions-item label="密钥">
                  <a-typography-text :copyable="{ text: totpInfo.secret }" class="secret">
                    {{ totpInfo.secret }}
                  </a-typography-text>
                </a-descriptions-item>
              </a-descriptions>
              <a-typography-paragraph type="secondary" style="margin: 12px 0 8px">
                添加成功后（显示为「{{ totpInfo.issuer }} ({{ totpInfo.account }})」），输入当前
                6 位验证码完成绑定：
              </a-typography-paragraph>
              <a-space>
                <a-input
                  v-model:value="totpCode"
                  placeholder="000000"
                  :maxlength="6"
                  style="width: 140px; letter-spacing: 3px; font-family: Consolas, monospace"
                />
                <a-button type="primary" :loading="totpBusy" @click="confirmTOTP">确认启用</a-button>
                <a-button @click="totpInfo = null">取消</a-button>
              </a-space>
            </div>
          </div>
        </template>
      </template>
    </a-card>

    <a-card title="修改密码">
      <a-form layout="vertical" style="max-width: 480px">
        <a-form-item label="当前密码">
          <a-input-password v-model:value="pwd.old_password" />
        </a-form-item>
        <a-form-item label="新密码（至少 64 位随机字符）">
          <a-input-password v-model:value="pwd.new_password" />
        </a-form-item>
        <a-form-item label="确认新密码">
          <a-input-password v-model:value="pwd.confirm" />
        </a-form-item>

        <a-button block style="margin-bottom: 12px" @click="onGeneratePwd">🎲 生成安全密码</a-button>

        <a-alert v-if="generatedPwd" type="warning" show-icon style="margin-bottom: 12px">
          <template #message>请复制并妥善保存该密码（关闭页面后无法找回）</template>
          <template #description>
            <a-typography-paragraph
              :copyable="{ text: generatedPwd }"
              style="margin-bottom: 0; font-family: Consolas, monospace; font-size: 12px; word-break: break-all"
            >{{ generatedPwd }}</a-typography-paragraph>
          </template>
        </a-alert>

        <a-button type="primary" danger :loading="savingPwd" @click="savePassword">修改密码</a-button>
      </a-form>
    </a-card>
  </div>
</template>

<style scoped lang="scss">
.settings {
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 720px;
  margin: 0 auto;
}

.totp-setup {
  display: flex;
  gap: 24px;
  align-items: flex-start;

  @media (max-width: 640px) {
    flex-direction: column;
  }

  .qr-box {
    flex-shrink: 0;
    text-align: center;

    img {
      width: 180px;
      height: 180px;
      border: 1px solid var(--ant-color-border-secondary, #f0f0f0);
      border-radius: 8px;
    }

    .qr-caption {
      margin-top: 6px;
      font-size: 12.5px;
      color: var(--ant-color-text-tertiary, #999);
    }
  }

  .manual-box {
    flex: 1;
    min-width: 0;
  }

  .secret {
    font-family: 'SFMono-Regular', Consolas, Menlo, monospace;
    font-size: 12.5px;
    word-break: break-all;
  }
}
</style>
