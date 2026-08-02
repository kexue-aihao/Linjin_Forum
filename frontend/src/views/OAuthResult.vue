<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()

const error = ref('')

onMounted(async () => {
  // token/错误信息放在 URL fragment（#token=... / #error=...），不经过服务器日志
  const params = new URLSearchParams(window.location.hash.slice(1))
  const token = params.get('token')
  const err = params.get('error')

  if (token) {
    userStore.setToken(token)
    await userStore.loadUser()
    router.replace('/')
    return
  }
  error.value = err || '登录失败，请重试'
})
</script>

<template>
  <div class="oauth-result">
    <a-result v-if="error" status="error" title="第三方登录失败" :sub-title="error">
      <template #extra>
        <a-button type="primary" @click="$router.replace('/login')">返回登录</a-button>
      </template>
    </a-result>
    <a-spin v-else size="large" tip="登录中…" />
  </div>
</template>

<style scoped>
.oauth-result {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
