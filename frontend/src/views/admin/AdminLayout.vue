<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const ready = ref(false)

const menu = [
  { key: 'admin-dashboard', label: '📊 仪表盘', path: '/admin' },
  { key: 'admin-users', label: '👥 用户管理', path: '/admin/users' },
  { key: 'admin-boards', label: '📁 版块管理', path: '/admin/boards' },
  { key: 'admin-content', label: '📝 内容审核', path: '/admin/content' },
  { key: 'admin-reports', label: '⚠️ 举报审核', path: '/admin/reports' },
  { key: 'admin-audit', label: '🚫 审计规则', path: '/admin/audit' },
  { key: 'admin-tags', label: '🏷 标签管理', path: '/admin/tags' },
  { key: 'admin-site', label: '⚙️ 站点设置', path: '/admin/site' },
]

const activeKey = computed(() => (route.name as string) || 'admin-dashboard')

onMounted(async () => {
  await userStore.loadUser()
  if (userStore.user?.role !== 'admin') {
    message.error('需要管理员权限')
    router.replace('/')
    return
  }
  ready.value = true
})
</script>

<template>
  <div v-if="ready" class="admin">
    <aside class="admin-side">
      <div
        v-for="m in menu"
        :key="m.key"
        class="menu-item"
        :class="{ active: activeKey === m.key }"
        @click="router.push(m.path)"
      >
        {{ m.label }}
      </div>
    </aside>
    <div class="admin-body">
      <router-view />
    </div>
  </div>
</template>

<style scoped lang="scss">
.admin {
  display: flex;
  gap: 16px;
  align-items: flex-start;
}

.admin-side {
  width: 180px;
  flex-shrink: 0;
  background: var(--ant-color-bg-container, #fff);
  border-radius: 8px;
  padding: 8px;
  position: sticky;
  top: 88px;

  .menu-item {
    padding: 10px 14px;
    border-radius: 6px;
    cursor: pointer;
    font-size: 14px;
    margin-bottom: 2px;

    &:hover {
      background: var(--ant-color-fill-quaternary, #f5f5f5);
    }

    &.active {
      background: var(--ant-color-primary-bg, #e6f4ff);
      color: var(--ant-color-primary, #1677ff);
      font-weight: 500;
    }
  }
}

.admin-body {
  flex: 1;
  min-width: 0;
}
</style>
