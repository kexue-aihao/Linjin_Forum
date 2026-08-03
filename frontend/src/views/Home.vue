<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { EditOutlined } from '@ant-design/icons-vue'
import { useUserStore } from '@/stores/user'
import { fetchBoards, fetchTags, fetchThreads } from '@/api/forum'
import type { Board, Tag, Thread } from '@/types'
import ThreadListItem from '@/components/ThreadListItem.vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const boards = ref<Board[]>([])
const tags = ref<Tag[]>([])
const threads = ref<Thread[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const sort = ref<'latest' | 'hot'>('latest')
const activeTag = ref<string>((route.query.tag as string) || '')
const loading = ref(false)

async function loadThreads() {
  loading.value = true
  try {
    const res = await fetchThreads({
      page: page.value,
      page_size: pageSize,
      sort: sort.value,
      ...(activeTag.value ? { tag: activeTag.value } : {}),
    })
    threads.value = res.items
    total.value = res.total
  } finally {
    loading.value = false
  }
}

watch([sort, activeTag], () => {
  page.value = 1
  loadThreads()
})
watch(page, loadThreads)
watch(
  () => route.query.tag,
  (t) => {
    activeTag.value = (t as string) || ''
  },
)

onMounted(async () => {
  userStore.loadUser()
  loadThreads()
  boards.value = await fetchBoards()
  tags.value = await fetchTags()
})
</script>

<template>
  <div class="home">
    <div class="feed">
      <a-card class="feed-panel" :body-style="{ padding: 0 }">
        <div class="feed-header">
          <a-radio-group v-model:value="sort" class="sort-switch" size="small">
            <a-radio-button value="latest">最新</a-radio-button>
            <a-radio-button value="hot">热门</a-radio-button>
          </a-radio-group>
          <a-tag
            v-if="activeTag"
            closable
            class="active-filter"
            @close="router.push('/')"
          >#{{ activeTag }}</a-tag>
          <div class="spacer" />
          <a-button type="primary" @click="router.push('/threads/new')">
            <EditOutlined /> 发帖
          </a-button>
        </div>
        <a-spin :spinning="loading">
          <template v-if="threads.length">
            <ThreadListItem v-for="t in threads" :key="t.id" :thread="t" show-board />
          </template>
          <a-empty v-else-if="!loading" description="还没有帖子，来发第一帖吧" style="padding: 48px 0" />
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

    <aside class="sidebar">
      <a-card title="版块" size="small" class="sidebar-card" :body-style="{ padding: '8px 16px 14px' }">
        <div
          v-for="b in boards"
          :key="b.id"
          class="board-row"
          @click="router.push(`/boards/${b.id}`)"
        >
          <div>
            <div class="board-name">{{ b.name }}</div>
            <div class="board-desc">{{ b.description }}</div>
          </div>
          <span class="board-count">{{ b.thread_count }} 帖</span>
        </div>
        <a-empty v-if="!boards.length" :image-style="{ height: '40px' }" description="暂无版块" />
      </a-card>

      <a-card title="热门标签" size="small" class="sidebar-card" :body-style="{ padding: '12px 16px 16px' }">
        <div class="tag-cloud">
          <a-tag
            v-for="t in tags.slice(0, 20)"
            :key="t.id"
            :color="activeTag === t.name ? 'blue' : undefined"
            class="cloud-tag"
            @click="router.push({ path: '/', query: { tag: t.name } })"
          >#{{ t.name }} <span class="tag-num">{{ t.thread_count }}</span></a-tag>
          <a-empty v-if="!tags.length" :image-style="{ height: '40px' }" description="暂无标签" />
        </div>
      </a-card>
    </aside>
  </div>
</template>

<style scoped lang="scss">
.home {
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.feed-panel,
.sidebar-card {
  overflow: hidden;
}

.feed {
  flex: 1;
  min-width: 0;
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

.active-filter {
  background: var(--ant-color-primary-bg);
  border-color: transparent;
  color: var(--ant-color-primary);
}

.pager {
  display: flex;
  justify-content: center;
  padding: 16px;
}

.sidebar {
  width: 280px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 16px;

  @media (max-width: 900px) {
    display: none;
  }
}

.board-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  padding: 8px 4px;
  border-radius: 6px;
  cursor: pointer;

  &:hover {
    background: var(--ant-color-fill-quaternary, #f2eee8);
  }

  .board-name {
    font-weight: 500;
    font-size: 14px;
  }

  .board-desc {
    font-size: 12px;
    color: var(--ant-color-text-tertiary, #999);
    overflow: hidden;
    text-overflow: ellipsis;
    display: -webkit-box;
    -webkit-line-clamp: 1;
    -webkit-box-orient: vertical;
  }

  .board-count {
    flex-shrink: 0;
    font-size: 12px;
    color: var(--ant-color-text-tertiary, #999);
  }
}

.tag-cloud {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;

  .cloud-tag {
    cursor: pointer;
    margin-inline-end: 0;
  }

  .tag-num {
    opacity: 0.6;
    font-size: 11px;
  }
}
</style>
