<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { fetchUserPosts, fetchUserProfile, fetchUserThreads } from '@/api/social'
import type { Post, Thread, User } from '@/types'
import { relativeTime } from '@/utils/time'
import ThreadListItem from '@/components/ThreadListItem.vue'
import UserAvatar from '@/components/UserAvatar.vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const userId = ref(0)
const user = ref<User | null>(null)
const likeReceived = ref(0)
const tab = ref<'threads' | 'posts'>('threads')

const threads = ref<Thread[]>([])
const threadTotal = ref(0)
const threadPage = ref(1)

const posts = ref<Post[]>([])
const postTotal = ref(0)
const postPage = ref(1)

const pageSize = 20
const loading = ref(true)

const isMe = computed(() => userStore.user?.id === userId.value)

async function loadProfile() {
  loading.value = true
  try {
    const p = await fetchUserProfile(userId.value)
    user.value = p.user
    likeReceived.value = p.like_received
  } finally {
    loading.value = false
  }
}

async function loadThreads() {
  const res = await fetchUserThreads(userId.value, threadPage.value)
  threads.value = res.items
  threadTotal.value = res.total
}

async function loadPosts() {
  const res = await fetchUserPosts(userId.value, postPage.value)
  posts.value = res.items
  postTotal.value = res.total
}

async function init() {
  const id = Number(route.params.id || 0)
  if (id > 0) {
    userId.value = id
  } else {
    // /profile 我的主页
    await userStore.loadUser()
    if (!userStore.user) {
      router.replace({ name: 'login', query: { redirect: route.fullPath } })
      return
    }
    userId.value = userStore.user.id
  }
  threadPage.value = 1
  postPage.value = 1
  await Promise.all([loadProfile(), loadThreads(), loadPosts()])
}

watch(() => route.params.id, init)
watch(threadPage, loadThreads)
watch(postPage, loadPosts)

onMounted(init)
</script>

<template>
  <a-spin :spinning="loading">
    <div v-if="user" class="profile">
      <a-card :body-style="{ padding: '24px' }">
        <div class="head">
          <UserAvatar :user="user" :size="72" :link="false" />
          <div class="info">
            <div class="name-line">
              <span class="nickname">{{ user.nickname || user.username }}</span>
              <a-tag v-if="user.role === 'admin'" color="volcano">管理员</a-tag>
              <a-tag v-if="user.status === 'banned'" color="red">已封禁</a-tag>
            </div>
            <div class="username">@{{ user.username }}</div>
            <div v-if="user.bio" class="bio">{{ user.bio }}</div>
            <div class="join">加入于 {{ relativeTime(user.created_at) }}</div>
          </div>
          <div class="actions">
            <a-button v-if="isMe" @click="router.push('/settings')">编辑资料</a-button>
            <a-button
              v-else-if="userStore.token"
              type="primary"
              @click="router.push({ path: '/messages', query: { with: user.id } })"
            >发私信</a-button>
          </div>
        </div>
        <a-divider style="margin: 16px 0" />
        <div class="stats">
          <div class="stat">
            <div class="num">{{ user.thread_count ?? 0 }}</div>
            <div class="label">主题</div>
          </div>
          <div class="stat">
            <div class="num">{{ user.post_count ?? 0 }}</div>
            <div class="label">回复</div>
          </div>
          <div class="stat">
            <div class="num">{{ likeReceived }}</div>
            <div class="label">获赞</div>
          </div>
        </div>
      </a-card>

      <a-card :body-style="{ padding: 0 }">
        <a-tabs v-model:active-key="tab" class="tabs">
          <a-tab-pane key="threads" :tab="`主题（${threadTotal}）`">
            <template v-if="threads.length">
              <ThreadListItem v-for="t in threads" :key="t.id" :thread="t" show-board />
            </template>
            <a-empty v-else description="还没有发布主题" style="padding: 40px 0" />
            <div v-if="threadTotal > pageSize" class="pager">
              <a-pagination
                v-model:current="threadPage"
                :total="threadTotal"
                :page-size="pageSize"
                :show-size-changer="false"
              />
            </div>
          </a-tab-pane>
          <a-tab-pane key="posts" :tab="`回复（${postTotal}）`">
            <template v-if="posts.length">
              <div
                v-for="p in posts"
                :key="p.id"
                class="post-row"
                @click="router.push(`/threads/${p.thread_id}`)"
              >
                <div class="post-content">{{ p.content }}</div>
                <div class="post-meta">
                  回复于《{{ p.thread_title }}》 · {{ relativeTime(p.created_at) }}
                </div>
              </div>
            </template>
            <a-empty v-else description="还没有回复" style="padding: 40px 0" />
            <div v-if="postTotal > pageSize" class="pager">
              <a-pagination
                v-model:current="postPage"
                :total="postTotal"
                :page-size="pageSize"
                :show-size-changer="false"
              />
            </div>
          </a-tab-pane>
        </a-tabs>
      </a-card>
    </div>
  </a-spin>
</template>

<style scoped lang="scss">
.profile {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.head {
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.info {
  flex: 1;
  min-width: 0;
}

.name-line {
  display: flex;
  align-items: center;
  gap: 8px;

  .nickname {
    font-size: 20px;
    font-weight: 600;
  }
}

.username {
  color: var(--ant-color-text-tertiary, #999);
  font-size: 13px;
  margin-top: 2px;
}

.bio {
  margin-top: 8px;
  color: var(--ant-color-text-secondary, #666);
}

.join {
  margin-top: 6px;
  font-size: 12px;
  color: var(--ant-color-text-tertiary, #999);
}

.stats {
  display: flex;
  gap: 48px;

  .stat {
    text-align: center;

    .num {
      font-size: 20px;
      font-weight: 600;
    }

    .label {
      font-size: 12.5px;
      color: var(--ant-color-text-tertiary, #999);
    }
  }
}

.tabs {
  :deep(.ant-tabs-nav) {
    padding: 0 16px;
    margin-bottom: 0;
  }
}

.post-row {
  padding: 14px 16px;
  border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);
  cursor: pointer;

  &:hover {
    background: var(--ant-color-fill-quaternary, #fafafa);
  }

  &:last-child {
    border-bottom: none;
  }

  .post-content {
    font-size: 14px;
    overflow: hidden;
    text-overflow: ellipsis;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
  }

  .post-meta {
    margin-top: 4px;
    font-size: 12.5px;
    color: var(--ant-color-text-tertiary, #999);
  }
}

.pager {
  display: flex;
  justify-content: center;
  padding: 16px;
}
</style>
