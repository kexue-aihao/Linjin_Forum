<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { fetchNotifications, markNotificationsRead } from '@/api/social'
import type { Notification } from '@/types'
import { relativeTime } from '@/utils/time'
import UserAvatar from '@/components/UserAvatar.vue'

const router = useRouter()

const items = ref<Notification[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const unreadOnly = ref(false)
const loading = ref(false)

const typeText: Record<string, string> = {
  reply: '回复了你',
  like: '赞了你的内容',
  message: '给你发了私信',
  heat: '加热了你的帖子',
  system: '系统通知',
}

async function load() {
  loading.value = true
  try {
    const res = await fetchNotifications(page.value, unreadOnly.value)
    items.value = res.items
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function markAll() {
  await markNotificationsRead()
  await load()
}

async function open(n: Notification) {
  if (!n.is_read) {
    markNotificationsRead([n.id])
    n.is_read = true
  }
  if (n.thread_id) {
    router.push(`/threads/${n.thread_id}`)
  } else if (n.type === 'message' && n.actor_id) {
    router.push({ path: '/messages', query: { with: n.actor_id } })
  }
}

function toggleFilter(unread: boolean) {
  unreadOnly.value = unread
  page.value = 1
  load()
}

function changePage(p: number) {
  page.value = p
  load()
}

onMounted(load)
</script>

<template>
  <a-card title="通知中心" :body-style="{ padding: 0 }">
    <template #extra>
      <a-space>
        <a-radio-group
          :value="unreadOnly ? 'unread' : 'all'"
          size="small"
          @change="(e: any) => toggleFilter(e.target.value === 'unread')"
        >
          <a-radio-button value="all">全部</a-radio-button>
          <a-radio-button value="unread">未读</a-radio-button>
        </a-radio-group>
        <a-button size="small" @click="markAll">全部已读</a-button>
      </a-space>
    </template>

    <a-spin :spinning="loading">
      <template v-if="items.length">
        <div
          v-for="n in items"
          :key="n.id"
          class="notice"
          :class="{ unread: !n.is_read }"
          @click="open(n)"
        >
          <UserAvatar v-if="n.actor" :user="n.actor" :size="36" :link="false" />
          <a-avatar v-else :size="36">系</a-avatar>
          <div class="notice-main">
            <div class="line1">
              <span class="actor">{{ n.actor?.nickname || n.actor?.username || '系统' }}</span>
              <span class="action">{{ typeText[n.type] ?? n.type }}</span>
              <span v-if="n.thread" class="thread-title">《{{ n.thread.title }}》</span>
            </div>
            <div v-if="n.content" class="line2">{{ n.content }}</div>
            <div class="line3">{{ relativeTime(n.created_at) }}</div>
          </div>
          <span v-if="!n.is_read" class="dot" />
        </div>
      </template>
      <a-empty v-else-if="!loading" description="暂无通知" style="padding: 48px 0" />
    </a-spin>

    <div v-if="total > pageSize" class="pager">
      <a-pagination
        :current="page"
        :total="total"
        :page-size="pageSize"
        :show-size-changer="false"
        @change="changePage"
      />
    </div>
  </a-card>
</template>

<style scoped lang="scss">
.notice {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);
  cursor: pointer;
  transition: background 0.2s;

  &:hover {
    background: var(--ant-color-fill-quaternary, #fafafa);
  }

  &.unread {
    background: var(--ant-color-primary-bg, #e6f4ff);

    &:hover {
      background: var(--ant-color-primary-bg-hover, #bae0ff);
    }
  }

  &:last-child {
    border-bottom: none;
  }
}

.notice-main {
  flex: 1;
  min-width: 0;
}

.line1 {
  font-size: 14px;

  .actor {
    font-weight: 500;
  }

  .action {
    margin-left: 6px;
    color: var(--ant-color-text-secondary, #666);
  }

  .thread-title {
    color: var(--ant-color-primary, #1677ff);
  }
}

.line2 {
  margin-top: 2px;
  font-size: 13px;
  color: var(--ant-color-text-secondary, #666);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.line3 {
  margin-top: 2px;
  font-size: 12px;
  color: var(--ant-color-text-tertiary, #999);
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--ant-color-error, #ff4d4f);
  flex-shrink: 0;
  margin-top: 6px;
}

.pager {
  display: flex;
  justify-content: center;
  padding: 16px;
}
</style>
