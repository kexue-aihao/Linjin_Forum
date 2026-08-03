<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Modal, message } from 'ant-design-vue'
import {
  DeleteOutlined,
  EditOutlined,
  FireOutlined,
  LikeOutlined,
  LockOutlined,
  MessageOutlined,
  MoreOutlined,
  PushpinOutlined,
  StarOutlined,
  TrophyOutlined,
  WarningOutlined,
} from '@ant-design/icons-vue'
import { useUserStore } from '@/stores/user'
import {
  createPost,
  deletePost,
  deleteThread,
  fetchCheckinStatus,
  fetchLikeStatus,
  fetchPosts,
  fetchThread,
  heatThread,
  submitReport,
  toggleLike,
  type ReportTarget,
} from '@/api/forum'
import {
  setThreadEssence,
  setThreadFeatured,
  setThreadLocked,
  setThreadPinned,
} from '@/api/admin'
import type { Post, Thread } from '@/types'
import { fullTime, relativeTime } from '@/utils/time'
import MarkdownEditor from '@/components/MarkdownEditor.vue'
import MarkdownView from '@/components/MarkdownView.vue'
import PollCard from '@/components/PollCard.vue'
import UserAvatar from '@/components/UserAvatar.vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const threadId = Number(route.params.id)
const thread = ref<Thread | null>(null)
const posts = ref<Post[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(true)

const liked = ref(false)
const likeCount = ref(0)
const postLikes = ref<Record<number, { liked: boolean; count: number }>>({})

const replyContent = ref('')
const replyTo = ref<Post | null>(null)
const submitting = ref(false)

const loggedIn = computed(() => !!userStore.token)
const me = computed(() => userStore.user)
const canManageThread = computed(
  () => me.value && thread.value && (me.value.id === thread.value.author_id || me.value.role === 'admin'),
)
const isAdmin = computed(() => me.value?.role === 'admin')

// ---- 加热 ----
const heatOpen = ref(false)
const heatPoints = ref(1)
const myPoints = ref(0)
const heatSubmitting = ref(false)

async function openHeat() {
  if (!loggedIn.value) {
    router.push({ name: 'login', query: { redirect: route.fullPath } })
    return
  }
  try {
    const s = await fetchCheckinStatus()
    myPoints.value = s.points
  } catch {
    myPoints.value = 0
  }
  if (myPoints.value <= 0) {
    message.warning('积分不足，先去页头「签到」领取今日积分吧（每天 1-10 分）')
    return
  }
  heatPoints.value = 1
  heatOpen.value = true
}

async function doHeat() {
  if (!thread.value) return
  heatSubmitting.value = true
  try {
    const r = await heatThread(threadId, heatPoints.value)
    thread.value.heat_count = r.heat_count
    myPoints.value = r.points
    heatOpen.value = false
    message.success(`加热成功，帖子热度 +${heatPoints.value}`)
  } finally {
    heatSubmitting.value = false
  }
}

// ---- 管理员操作（置顶/精华/锁定/收录） ----
const adminActing = ref(false)

async function adminToggle(kind: 'pin' | 'essence' | 'lock' | 'feature') {
  if (!thread.value) return
  adminActing.value = true
  try {
    const t = thread.value
    if (kind === 'pin') await setThreadPinned(t.id, !t.is_pinned)
    else if (kind === 'essence') await setThreadEssence(t.id, !t.is_essence)
    else if (kind === 'lock') await setThreadLocked(t.id, t.status !== 'locked')
    else await setThreadFeatured(t.id, !t.is_featured)
    await loadThread()
    message.success('操作成功')
  } finally {
    adminActing.value = false
  }
}

async function loadThread() {
  thread.value = await fetchThread(threadId)
  likeCount.value = thread.value.like_count
}

async function loadPosts() {
  const res = await fetchPosts(threadId, page.value, pageSize)
  posts.value = res.items
  total.value = res.total
}

async function loadLikeState() {
  if (!loggedIn.value) return
  const s = await fetchLikeStatus('thread', threadId)
  liked.value = s.liked
  likeCount.value = s.like_count
}

async function onToggleThreadLike() {
  if (!loggedIn.value) {
    router.push({ name: 'login', query: { redirect: route.fullPath } })
    return
  }
  const s = await toggleLike('thread', threadId)
  liked.value = s.liked
  likeCount.value = s.like_count
}

async function onTogglePostLike(p: Post) {
  if (!loggedIn.value) {
    router.push({ name: 'login', query: { redirect: route.fullPath } })
    return
  }
  const s = await toggleLike('post', p.id)
  postLikes.value[p.id] = { liked: s.liked, count: s.like_count }
}

function postLikeState(p: Post) {
  return postLikes.value[p.id] ?? { liked: false, count: p.like_count }
}

function startReply(p?: Post) {
  if (!loggedIn.value) {
    router.push({ name: 'login', query: { redirect: route.fullPath } })
    return
  }
  replyTo.value = p ?? null
  document.getElementById('reply-editor')?.scrollIntoView({ behavior: 'smooth', block: 'center' })
}

async function submitReply() {
  const content = replyContent.value.trim()
  if (!content) {
    message.warning('回复内容不能为空')
    return
  }
  submitting.value = true
  try {
    await createPost(threadId, content, replyTo.value?.id ?? 0)
    message.success('回复成功')
    replyContent.value = ''
    replyTo.value = null
    await Promise.all([loadPosts(), loadThread()])
  } finally {
    submitting.value = false
  }
}

function onDeleteThread() {
  Modal.confirm({
    title: '删除帖子',
    content: '确定删除这篇帖子吗？该操作不可恢复。',
    okText: '删除',
    okType: 'danger',
    cancelText: '取消',
    async onOk() {
      await deleteThread(threadId)
      message.success('已删除')
      router.push('/')
    },
  })
}

function onDeletePost(p: Post) {
  Modal.confirm({
    title: '删除回复',
    content: '确定删除这条回复吗？',
    okText: '删除',
    okType: 'danger',
    cancelText: '取消',
    async onOk() {
      await deletePost(p.id)
      message.success('已删除')
      await loadPosts()
    },
  })
}

function canManagePost(p: Post) {
  return me.value && (me.value.id === p.author_id || me.value.role === 'admin')
}

// ---- 举报 ----
const reportOpen = ref(false)
const reportTarget = ref<{ type: ReportTarget; id: number } | null>(null)
const reportReason = ref('')
const reportSubmitting = ref(false)

function openReport(type: ReportTarget, id: number) {
  if (!loggedIn.value) {
    router.push({ name: 'login', query: { redirect: route.fullPath } })
    return
  }
  reportTarget.value = { type, id }
  reportReason.value = ''
  reportOpen.value = true
}

async function doReport() {
  const reason = reportReason.value.trim()
  if (reason.length < 2) {
    message.warning('请填写举报理由（至少 2 个字）')
    return
  }
  if (!reportTarget.value) return
  reportSubmitting.value = true
  try {
    await submitReport(reportTarget.value.type, reportTarget.value.id, reason)
    message.success('举报已提交，管理员会尽快审核')
    reportOpen.value = false
  } finally {
    reportSubmitting.value = false
  }
}

async function changePage(p: number) {
  page.value = p
  await loadPosts()
}

onMounted(async () => {
  userStore.loadUser()
  loading.value = true
  try {
    await Promise.all([loadThread(), loadPosts()])
    loadLikeState()
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <a-spin :spinning="loading">
    <div v-if="thread" class="thread-detail">
      <a-card class="thread-panel" :body-style="{ padding: '20px 24px' }">
        <a-breadcrumb class="crumb">
          <a-breadcrumb-item><a @click="router.push('/')">首页</a></a-breadcrumb-item>
          <a-breadcrumb-item v-if="thread.board">
            <a @click="router.push(`/boards/${thread.board.id}`)">{{ thread.board.name }}</a>
          </a-breadcrumb-item>
          <a-breadcrumb-item>正文</a-breadcrumb-item>
        </a-breadcrumb>

        <h1 class="title">
          <span class="title-flags">
            <span v-if="thread.is_pinned" class="status-badge"><PushpinOutlined /> 置顶</span>
            <span v-if="thread.is_essence" class="status-badge"><StarOutlined /> 精华</span>
            <span v-if="thread.is_featured" class="status-badge"><TrophyOutlined /> 官方收录</span>
            <span v-if="thread.status === 'locked'" class="status-badge"><LockOutlined /> 已锁定</span>
          </span>
          <span>{{ thread.title }}</span>
        </h1>

        <a-alert
          v-if="thread.is_featured"
          type="success"
          show-icon
          class="featured-banner"
          message="本帖已被官方收录"
        />

        <div class="author-line">
          <UserAvatar :user="thread.author" :size="36" />
          <div class="author-meta">
            <span class="name">{{ thread.author?.nickname || thread.author?.username }}</span>
            <span class="time" :title="fullTime(thread.created_at)">
              发布于 {{ relativeTime(thread.created_at) }} · {{ thread.view_count }} 次浏览
            </span>
          </div>
          <div class="spacer" />
          <template v-if="canManageThread">
            <a-button size="small" @click="router.push(`/threads/${thread.id}/edit`)">
              <EditOutlined /> 编辑
            </a-button>
            <a-button size="small" danger @click="onDeleteThread">
              <DeleteOutlined /> 删除
            </a-button>
          </template>
          <a-dropdown v-if="isAdmin">
            <a-button size="small" :loading="adminActing" aria-label="帖子管理">
              <MoreOutlined /> 管理
            </a-button>
            <template #overlay>
              <a-menu>
                <a-menu-item key="pin" @click="adminToggle('pin')">
                  {{ thread.is_pinned ? '取消置顶' : '置顶' }}
                </a-menu-item>
                <a-menu-item key="essence" @click="adminToggle('essence')">
                  {{ thread.is_essence ? '取消精华' : '设为精华' }}
                </a-menu-item>
                <a-menu-item key="feature" @click="adminToggle('feature')">
                  {{ thread.is_featured ? '取消官方收录' : '官方收录' }}
                </a-menu-item>
                <a-menu-item key="lock" @click="adminToggle('lock')">
                  {{ thread.status === 'locked' ? '解锁' : '锁定' }}
                </a-menu-item>
              </a-menu>
            </template>
          </a-dropdown>
        </div>

        <MarkdownView :html="thread.content_html || ''" class="content" />

        <PollCard
          v-if="thread.poll"
          :poll="thread.poll"
          :thread-id="threadId"
          :logged-in="loggedIn"
          @require-login="router.push({ name: 'login', query: { redirect: route.fullPath } })"
        />

        <div class="tag-line">
          <a-tag
            v-for="t in thread.tags"
            :key="t.id"
            class="topic-tag"
            @click="router.push({ path: '/', query: { tag: t.name } })"
          >#{{ t.name }}</a-tag>
        </div>

        <div class="action-line">
          <a-button :type="liked ? 'primary' : 'default'" @click="onToggleThreadLike">
            <LikeOutlined /> {{ liked ? '已赞' : '点赞' }} {{ likeCount }}
          </a-button>
          <a-button @click="openHeat"><FireOutlined /> 加热 {{ thread.heat_count || '' }}</a-button>
          <a-button @click="startReply()"><MessageOutlined /> 回复</a-button>
          <a-button
            v-if="!canManageThread"
            type="text"
            class="report-btn"
            @click="openReport('thread', thread.id)"
          ><WarningOutlined /> 举报</a-button>
        </div>
      </a-card>

      <a-card
        class="replies-panel"
        :title="`全部回复（${thread.reply_count}）`"
        :body-style="{ padding: posts.length ? 0 : undefined }"
      >
        <template v-if="posts.length">
          <div v-for="(p, idx) in posts" :key="p.id" class="post">
            <UserAvatar :user="p.author" :size="36" />
            <div class="post-main">
              <div class="post-head">
                <span class="name">{{ p.author?.nickname || p.author?.username }}</span>
                <span class="floor">#{{ (page - 1) * pageSize + idx + 1 }}</span>
                <span class="time" :title="fullTime(p.created_at)">{{ relativeTime(p.created_at) }}</span>
              </div>
              <MarkdownView :html="p.content_html" />
              <div class="post-actions">
                <a-button type="text" size="small" @click="onTogglePostLike(p)">
                  <LikeOutlined /> {{ postLikeState(p).count || '' }}
                </a-button>
                <a-button type="text" size="small" @click="startReply(p)">
                  <MessageOutlined /> 回复
                </a-button>
                <a-button v-if="canManagePost(p)" type="text" size="small" danger @click="onDeletePost(p)">
                  删除
                </a-button>
                <a-button
                  v-else
                  type="text"
                  size="small"
                  class="report-btn"
                  @click="openReport('post', p.id)"
                ><WarningOutlined /> 举报</a-button>
              </div>

              <!-- 嵌套回复 -->
              <div v-if="p.replies?.length" class="replies">
                <div v-for="r in p.replies" :key="r.id" class="reply">
                  <UserAvatar :user="r.author" :size="24" />
                  <div class="reply-main">
                    <div class="post-head">
                      <span class="name">{{ r.author?.nickname || r.author?.username }}</span>
                      <span class="time">{{ relativeTime(r.created_at) }}</span>
                    </div>
                    <MarkdownView :html="r.content_html" />
                    <div class="post-actions">
                      <a-button
                        v-if="canManagePost(r)"
                        type="text"
                        size="small"
                        danger
                        @click="onDeletePost(r)"
                      >删除</a-button>
                      <a-button
                        v-else
                        type="text"
                        size="small"
                        class="report-btn"
                        @click="openReport('post', r.id)"
                      >举报</a-button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>
        <a-empty v-else description="还没有回复，来抢沙发" />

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

      <a-modal
        v-model:open="heatOpen"
        title="给帖子加热"
        :confirm-loading="heatSubmitting"
        ok-text="加热"
        cancel-text="取消"
        @ok="doHeat"
      >
        <a-typography-paragraph type="secondary">
          消耗积分提升帖子热度（1 积分 = 1 热度），热度越高在「热门」排序中越靠前。
          积分通过每日签到获得（每天随机 1-10 分）。
        </a-typography-paragraph>
        <a-space align="center">
          <span>加热积分：</span>
          <a-input-number v-model:value="heatPoints" :min="1" :max="myPoints" />
          <span class="heat-balance">当前可用 {{ myPoints }} 分</span>
        </a-space>
      </a-modal>

      <a-modal
        v-model:open="reportOpen"
        title="举报内容"
        :confirm-loading="reportSubmitting"
        ok-text="提交举报"
        cancel-text="取消"
        @ok="doReport"
      >
        <a-typography-paragraph type="secondary">
          请描述该内容违规的原因（如垃圾广告、人身攻击、违法信息等），管理员将尽快审核处理。
        </a-typography-paragraph>
        <a-textarea
          v-model:value="reportReason"
          placeholder="举报理由（2-500 字）"
          :maxlength="500"
          show-count
          :rows="4"
        />
      </a-modal>

      <a-card id="reply-editor" class="reply-editor-panel" :title="replyTo ? `回复 @${replyTo.author?.nickname || replyTo.author?.username}` : '发表回复'">
        <template v-if="replyTo" #extra>
          <a-button type="text" size="small" @click="replyTo = null">取消引用</a-button>
        </template>
        <template v-if="thread.status === 'locked'">
          <a-alert type="warning" message="帖子已锁定，无法回复" show-icon />
        </template>
        <template v-else-if="loggedIn">
          <MarkdownEditor v-model="replyContent" />
          <div class="submit-line">
            <a-button type="primary" :loading="submitting" @click="submitReply">发表回复</a-button>
          </div>
        </template>
        <template v-else>
          <a-alert type="info" show-icon>
            <template #message>
              <a @click="router.push({ name: 'login', query: { redirect: route.fullPath } })">登录</a>
              后才能回复
            </template>
          </a-alert>
        </template>
      </a-card>
    </div>
  </a-spin>
</template>

<style scoped lang="scss">
.thread-detail {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.crumb {
  margin-bottom: 12px;
}

.featured-banner {
  margin-bottom: 16px;
}

.heat-balance {
  font-size: 12.5px;
  color: var(--ant-color-text-tertiary, #999);
}

.title {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
  font-size: 22px;
  font-weight: 600;
  line-height: 1.4;
  margin: 0 0 16px;
}

.title-flags {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 4px;
}

.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 3px 6px;
  border: 1px solid var(--ant-color-border);
  border-radius: 5px;
  color: var(--ant-color-text-secondary);
  font-size: 11px;
  font-weight: 500;
  line-height: 16px;
  vertical-align: middle;
}

.author-line {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);

  .author-meta {
    display: flex;
    flex-direction: column;

    .name {
      font-weight: 500;
      font-size: 14px;
    }

    .time {
      font-size: 12px;
      color: var(--ant-color-text-tertiary, #999);
    }
  }

  .spacer {
    flex: 1;
  }
}

.content {
  padding: 16px 0;
}

.tag-line {
  .topic-tag {
    cursor: pointer;
  }
}

.action-line {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 16px;
}

.post {
  display: flex;
  gap: 12px;
  padding: 16px;
  border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);

  &:last-child {
    border-bottom: none;
  }
}

.post-main {
  flex: 1;
  min-width: 0;
}

.post-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;

  .name {
    font-weight: 500;
    font-size: 13.5px;
  }

  .floor {
    font-size: 12px;
    color: var(--ant-color-text-quaternary, #ccc);
  }

  .time {
    font-size: 12px;
    color: var(--ant-color-text-tertiary, #999);
  }
}

.post-actions {
  display: flex;
  gap: 4px;
  margin-top: 4px;
}

.report-btn {
  color: var(--ant-color-text-tertiary, #999);
}

.replies {
  margin-top: 8px;
  padding: 8px 12px;
  background: var(--ant-color-fill-quaternary, #fafafa);
  border: 1px solid var(--ant-color-border-secondary);
  border-radius: 6px;

  .reply {
    display: flex;
    gap: 8px;
    padding: 8px 0;

    &:not(:last-child) {
      border-bottom: 1px dashed var(--ant-color-border-secondary, #f0f0f0);
    }
  }

  .reply-main {
    flex: 1;
    min-width: 0;
  }
}

.pager {
  display: flex;
  justify-content: center;
  padding: 16px;
}

.submit-line {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}

@media (max-width: 640px) {
  .thread-panel :deep(.ant-card-body),
  .replies-panel :deep(.ant-card-body),
  .reply-editor-panel :deep(.ant-card-body) {
    padding: 16px;
  }

  .title {
    font-size: 20px;
  }

  .author-line {
    align-items: flex-start;
    flex-wrap: wrap;
  }

  .author-line .spacer {
    display: none;
  }

  .post {
    padding: 14px 0;
  }
}
</style>
