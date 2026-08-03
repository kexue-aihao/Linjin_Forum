<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { searchThreads } from '@/api/forum'
import type { Thread } from '@/types'
import ThreadListItem from '@/components/ThreadListItem.vue'

const route = useRoute()
const router = useRouter()

const keyword = ref((route.query.q as string) || '')
const input = ref(keyword.value)
const threads = ref<Thread[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)
const searched = ref(false)

async function search() {
  const q = keyword.value.trim()
  if (!q) return
  loading.value = true
  try {
    const res = await searchThreads(q, page.value)
    threads.value = res.items
    total.value = res.total
    searched.value = true
  } finally {
    loading.value = false
  }
}

function submit() {
  const q = input.value.trim()
  if (!q) return
  router.push({ path: '/search', query: { q } })
}

watch(
  () => route.query.q,
  (q) => {
    keyword.value = (q as string) || ''
    input.value = keyword.value
    page.value = 1
    if (keyword.value) search()
  },
)
watch(page, search)

onMounted(() => {
  if (keyword.value) search()
})
</script>

<template>
  <div class="search-page">
    <a-card :body-style="{ padding: '16px 20px' }">
      <a-input-search
        v-model:value="input"
        placeholder="搜索标题、正文和回复内容…"
        enter-button="搜索"
        size="large"
        @search="submit"
      />
    </a-card>

    <a-card v-if="searched" :body-style="{ padding: 0 }">
      <div class="result-head">
        「{{ keyword }}」共 {{ total }} 条结果
      </div>
      <a-spin :spinning="loading">
        <template v-if="threads.length">
          <ThreadListItem v-for="t in threads" :key="t.id" :thread="t" show-board />
        </template>
        <a-empty v-else-if="!loading" description="没有找到相关帖子" style="padding: 48px 0" />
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
.search-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.result-head {
  padding: 12px 16px;
  border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);
  color: var(--ant-color-text-secondary, #666);
  font-size: 13.5px;
}

.pager {
  display: flex;
  justify-content: center;
  padding: 16px;
}
</style>
