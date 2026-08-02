<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { useThemeStore } from '@/stores/theme'
import { useUserStore } from '@/stores/user'
import { useSiteStore } from '@/stores/site'
import { fetchMessageUnread, fetchNotificationUnread } from '@/api/social'
import { doCheckin, fetchCheckinStatus } from '@/api/forum'

const router = useRouter()
const themeStore = useThemeStore()
const userStore = useUserStore()
const siteStore = useSiteStore()

const loggedIn = computed(() => !!userStore.token)
const user = computed(() => userStore.user)

const searchInput = ref('')
const noticeUnread = ref(0)
const msgUnread = ref(0)
let pollTimer: number | undefined

async function refreshBadges() {
  if (!userStore.token) {
    noticeUnread.value = 0
    msgUnread.value = 0
    return
  }
  try {
    const [n, m] = await Promise.all([fetchNotificationUnread(), fetchMessageUnread()])
    noticeUnread.value = n
    msgUnread.value = m
  } catch {
    // 未登录/网络错误时静默
  }
}

// ---- 每日签到 ----
const checkedToday = ref(false)
const points = ref(0)
const checkinLoading = ref(false)

async function refreshCheckin() {
  if (!userStore.token) return
  try {
    const s = await fetchCheckinStatus()
    checkedToday.value = s.checked_today
    points.value = s.points
  } catch {
    // 静默
  }
}

async function onCheckin() {
  if (checkedToday.value) {
    message.info(`今天已签到，当前积分 ${points.value}`)
    return
  }
  checkinLoading.value = true
  try {
    const r = await doCheckin()
    checkedToday.value = true
    points.value = r.points
    message.success(`签到成功 +${r.points_earned} 积分，当前 ${r.points} 分（累计签到 ${r.total_days} 天）`)
  } finally {
    checkinLoading.value = false
  }
}

function onSearch() {
  const q = searchInput.value.trim()
  if (!q) return
  router.push({ path: '/search', query: { q } })
}

function onLogout() {
  userStore.logout()
  router.push('/login')
}

watch(loggedIn, () => {
  refreshBadges()
  refreshCheckin()
})

onMounted(() => {
  siteStore.load()
  userStore.loadUser()
  refreshBadges()
  refreshCheckin()
  pollTimer = window.setInterval(refreshBadges, 30_000)
})

onBeforeUnmount(() => {
  if (pollTimer) window.clearInterval(pollTimer)
})
</script>

<template>
  <a-layout class="main-layout">
    <a-layout-header class="header">
      <div class="logo" @click="router.push('/')">
        <span class="logo-icon">🔥</span>
        <span class="logo-text">{{ siteStore.name }}</span>
      </div>

      <div class="search-box">
        <a-input-search
          v-model:value="searchInput"
          placeholder="搜索帖子…"
          @search="onSearch"
        />
      </div>

      <div class="header-right">
        <a-button type="text" class="theme-btn" @click="themeStore.toggle()">
          {{ themeStore.isDark ? '☀️' : '🌙' }}
        </a-button>

        <template v-if="loggedIn">
          <a-tooltip :title="`当前积分 ${points}，加热帖子时消耗`">
            <a-button
              size="small"
              class="checkin-btn"
              :type="checkedToday ? 'default' : 'primary'"
              :loading="checkinLoading"
              @click="onCheckin"
            >{{ checkedToday ? `✓ 已签到 · ${points}` : '📅 签到' }}</a-button>
          </a-tooltip>
          <a-tooltip title="通知">
            <a-badge :count="noticeUnread" :offset="[-2, 6]" size="small">
              <a-button type="text" class="icon-btn" @click="router.push('/notifications')">🔔</a-button>
            </a-badge>
          </a-tooltip>
          <a-tooltip title="私信">
            <a-badge :count="msgUnread" :offset="[-2, 6]" size="small">
              <a-button type="text" class="icon-btn" @click="router.push('/messages')">✉️</a-button>
            </a-badge>
          </a-tooltip>
          <a-button type="primary" class="post-btn" @click="router.push('/threads/new')">发帖</a-button>
          <a-dropdown>
            <a-avatar
              class="avatar"
              :src="user?.avatar || undefined"
              style="background-color: #1677ff"
            >
              {{ (user?.nickname || user?.username)?.[0]?.toUpperCase() ?? 'U' }}
            </a-avatar>
            <template #overlay>
              <a-menu>
                <a-menu-item key="profile" @click="router.push('/profile')">个人主页</a-menu-item>
                <a-menu-item key="settings" @click="router.push('/settings')">设置</a-menu-item>
                <a-menu-item v-if="user?.role === 'admin'" key="admin" @click="router.push('/admin')">
                  管理后台
                </a-menu-item>
                <a-menu-divider />
                <a-menu-item key="logout" @click="onLogout">退出登录</a-menu-item>
              </a-menu>
            </template>
          </a-dropdown>
        </template>
        <template v-else>
          <a-button type="link" @click="router.push('/login')">登录</a-button>
          <a-button type="primary" @click="router.push('/register')">注册</a-button>
        </template>
      </div>
    </a-layout-header>
    <a-layout-content class="content">
      <router-view />
    </a-layout-content>
    <a-layout-footer class="footer">{{ siteStore.name }} ©2026 · 现代化社区论坛</a-layout-footer>
  </a-layout>
</template>

<style scoped lang="scss">
.main-layout {
  min-height: 100vh;
}

.header {
  position: sticky;
  top: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 0 24px;
  background: var(--header-bg, #fff);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);

  :global(.ant-layout-header) {
    line-height: normal;
  }
}

.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  font-size: 18px;
  font-weight: 600;
  flex-shrink: 0;
}

.logo-icon {
  font-size: 22px;
}

.search-box {
  flex: 1;
  max-width: 420px;

  @media (max-width: 640px) {
    display: none;
  }
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}

.icon-btn {
  font-size: 16px;
  padding: 4px 8px;
}

.post-btn {
  @media (max-width: 640px) {
    display: none;
  }
}

.avatar {
  cursor: pointer;
}

.content {
  padding: 24px;
  max-width: 1100px;
  width: 100%;
  margin: 0 auto;
}

.footer {
  text-align: center;
  color: var(--ant-color-text-tertiary, #999);
  padding: 16px;
}
</style>
