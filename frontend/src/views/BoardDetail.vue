<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { EditOutlined } from '@ant-design/icons-vue'
import { fetchBoard, fetchThreads } from '@/api/forum'
import type { Board, Thread } from '@/types'
import ThreadListItem from '@/components/ThreadListItem.vue'

const route = useRoute()
const router = useRouter()

const boardId = ref(Number(route.params.id))
const board = ref<Board | null>(null)
const threads = ref<Thread[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const sort = ref<'latest' | 'hot'>('latest')
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await fetchThreads({
      page: page.value,
      page_size: pageSize,
      board_id: boardId.value,
      sort: sort.value,
    })
    threads.value = res.items
    total.value = res.total
  } finally {
    loading.value = false
  }
}

watch([sort], () => {
  page.value = 1
  load()
})
watch(page, load)
watch(
  () => route.params.id,
  (id) => {
    if (!id) return
    boardId.value = Number(id)
    page.value = 1
    fetchBoard(boardId.value).then((b) => (board.value = b))
    load()
  },
)

onMounted(async () => {
  load()
  board.value = await fetchBoard(boardId.value)
})
</script>

<template>
  <div class="board-detail">
    <a-card v-if="board" class="board-head" :body-style="{ padding: '18px 20px' }">
      <a-breadcrumb class="crumb">
        <a-breadcrumb-item><a @click="router.push('/')">首页</a></a-breadcrumb-item>
        <a-breadcrumb-item>{{ board.name }}</a-breadcrumb-item>
      </a-breadcrumb>
      <div class="board-title">{{ board.name }}</div>
      <div class="board-desc">{{ board.description }}</div>
      <div class="board-stats">{{ board.thread_count }} 主题 · {{ board.post_count }} 回复</div>
    </a-card>

    <a-card class="feed-panel" :body-style="{ padding: 0 }">
      <div class="feed-header">
        <a-radio-group v-model:value="sort" class="sort-switch" size="small">
          <a-radio-button value="latest">最新</a-radio-button>
          <a-radio-button value="hot">热门</a-radio-button>
        </a-radio-group>
        <div class="spacer" />
        <a-button
          type="primary"
          @click="router.push({ path: '/threads/new', query: { board_id: boardId } })"
        ><EditOutlined /> 在本版发帖</a-button>
      </div>
      <a-spin :spinning="loading">
        <template v-if="threads.length">
          <ThreadListItem v-for="t in threads" :key="t.id" :thread="t" />
        </template>
        <a-empty v-else-if="!loading" description="本版还没有帖子" style="padding: 48px 0" />
      </a-spin>
      <div v-if="total > pageSize" class="pager">
        <a-pagination
          v-model:current="page"
          :total="total"
          :page-size="pageSize"
          :show-size-changer="false"
        />
      </div>
    </a-card>
  </div>
</template>

<style scoped lang="scss">
.board-detail {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.crumb {
  margin-bottom: 8px;
}

.board-title {
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.2px;
}

.board-desc {
  color: var(--ant-color-text-secondary, #666);
  margin-top: 4px;
}

.board-stats {
  color: var(--ant-color-text-tertiary, #999);
  font-size: 12.5px;
  margin-top: 8px;
}

.feed-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);

  .spacer {
    flex: 1;
  }

  :deep(.ant-radio-button-wrapper) {
    background: transparent;
    border-color: transparent;
    color: var(--ant-color-text-secondary);
  }

  :deep(.ant-radio-button-wrapper-checked) {
    background: var(--ant-color-fill-tertiary);
    border-color: var(--ant-color-border);
    color: var(--ant-color-text);
    box-shadow: none;
  }
}

.feed-panel {
  overflow: hidden;
}

.pager {
  display: flex;
  justify-content: center;
  padding: 16px;
}
</style>
