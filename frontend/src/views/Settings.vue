<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { useUserStore } from '@/stores/user'
import { updatePassword, updateProfile } from '@/api/social'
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

<style scoped>
.settings {
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 720px;
  margin: 0 auto;
}
</style>
